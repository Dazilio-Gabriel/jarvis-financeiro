package armazenamento

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ApagarConta e a revogacao do consentimento (LGPD, art. 8o, par. 5o, e art. 18, VI): remove o
// usuario e tudo o que so existe por causa dele. Se era o ultimo da familia, os lancamentos,
// categorias, regras, importacoes e investimentos da familia vao junto; se ainda ha outro
// membro, os dados sao tambem dele e ficam. Devolve se a familia foi apagada.
//
// Tudo numa transacao e com DELETE explicito tabela a tabela, na ordem das chaves estrangeiras:
// nao depende de ON DELETE CASCADE, que o TiDB so aplica em versao recente.
func (m *MySQL) ApagarConta(ctx context.Context, pnUsua int64) (bool, error) {
	loTx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer loTx.Rollback()

	var lnFami int64
	err = loTx.QueryRowContext(ctx, `SELECT familia_id FROM usuarios WHERE id = ? FOR UPDATE`, pnUsua).Scan(&lnFami)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNaoEncontrado
	}
	if err != nil {
		return false, err
	}

	for _, lcSQL := range []string{
		`DELETE FROM sessoes WHERE usuario_id = ?`,
		`DELETE FROM redefinicoes_senha WHERE usuario_id = ?`,
		`DELETE FROM uso_ia WHERE usuario_id = ?`,
		`DELETE FROM usuarios WHERE id = ?`,
	} {
		if _, err := loTx.ExecContext(ctx, lcSQL, pnUsua); err != nil {
			return false, fmt.Errorf("apagar conta: %w", err)
		}
	}

	// trava a familia antes de contar: convite aceito no mesmo instante nao entra numa familia sumindo
	var lnTrav int64
	if err := loTx.QueryRowContext(ctx, `SELECT id FROM familias WHERE id = ? FOR UPDATE`, lnFami).Scan(&lnTrav); err != nil {
		return false, err
	}
	var lnRest int
	if err := loTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM usuarios WHERE familia_id = ?`, lnFami).Scan(&lnRest); err != nil {
		return false, err
	}
	if lnRest > 0 {
		return false, loTx.Commit()
	}

	for _, lcSQL := range []string{
		`DELETE FROM transacoes WHERE familia_id = ?`,
		`DELETE FROM transacoes_removidas WHERE familia_id = ?`,
		`DELETE FROM faturas_ajuste WHERE familia_id = ?`,
		`DELETE FROM regras_categoria WHERE familia_id = ?`,
		`DELETE FROM categorias WHERE familia_id = ?`,
		`DELETE FROM importacoes WHERE familia_id = ?`,
		`DELETE FROM ativos_historico WHERE ativo_id IN (SELECT id FROM ativos WHERE familia_id = ?)`,
		`DELETE FROM ativos WHERE familia_id = ?`,
		`DELETE FROM familias WHERE id = ?`,
	} {
		if _, err := loTx.ExecContext(ctx, lcSQL, lnFami); err != nil {
			return false, fmt.Errorf("apagar dados da familia: %w", err)
		}
	}
	return true, loTx.Commit()
}
