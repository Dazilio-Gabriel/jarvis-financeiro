package armazenamento

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Usuario e quem esta logado, com a familia a que pertence
type Usuario struct {
	ID          int64
	FamiliaID   int64
	Nome        string
	Email       string
	FamiliaNome string
	Convite     string     // codigo para outra pessoa entrar na mesma familia
	ConsentiuEm *time.Time // aceite do aviso de privacidade no cadastro; nil = conta anterior a ele
	TemSenha    bool       // false = conta criada pelo Google, sem senha propria
}

var (
	ErrEmailEmUso      = errors.New("e-mail ja cadastrado")
	ErrConviteInvalido = errors.New("codigo de convite nao encontrado")
	ErrNaoEncontrado   = errors.New("nao encontrado")
	ErrSessaoExpirada  = errors.New("sessao expirada ou inexistente")
	ErrLinkInvalido    = errors.New("link de nova senha invalido, usado ou vencido")
	ErrSemAceite       = errors.New("conta inexistente; criar exige o aceite do aviso de privacidade")
	codigoDuplicadoSQL = uint16(1062)
	alfabetoConvite    = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // sem 0/O/1/I: codigo e lido em voz alta
	categoriasIniciais = []struct{ nome, cor string }{      // mesmas cores da migration 009
		{"Mercado", "#2a78d6"}, {"Alimentação", "#e2552d"}, {"Transporte", "#1baf7a"},
		{"Moradia", "#eda100"}, {"Lazer", "#e87ba4"}, {"Educação", "#008300"},
		{"Assinaturas", "#6250d6"}, {"Saúde", "#0f9bb0"}, {"Outros", "#a1978f"}, {"Entrada", "#7d8b98"},
	}
)

func gerarConvite() (string, error) {
	laByte := make([]byte, 10)
	if _, err := rand.Read(laByte); err != nil {
		return "", err
	}
	for i := range laByte {
		laByte[i] = alfabetoConvite[int(laByte[i])%len(alfabetoConvite)]
	}
	return string(laByte), nil
}

// Cadastrar cria o usuario. Regras da familia, nesta ordem:
//   - com codigo de convite: entra na familia dona do codigo;
//   - primeiro usuario do sistema E llDono: assume a familia 1, que ja tem os dados importados
//     antes do login existir (quem decide se o e-mail e o do dono e a camada web, pelo DONO_EMAIL);
//   - senao: cria uma familia nova, com as categorias iniciais.
func (m *MySQL) Cadastrar(ctx context.Context, pcNome, pcMail, pcHash, pcConv string, llDono bool) (Usuario, error) {
	return m.criarUsuario(ctx, pcNome, pcMail, pcHash, "", pcConv, llDono)
}

// criarUsuario grava o usuario na familia certa. pcGoog e o "sub" da conta Google (vazio no
// cadastro por senha); pcHash fica vazio no cadastro pelo Google, e login por senha nunca casa.
func (m *MySQL) criarUsuario(ctx context.Context, pcNome, pcMail, pcHash, pcGoog, pcConv string, llDono bool) (Usuario, error) {
	loTx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return Usuario{}, err
	}
	defer loTx.Rollback()

	lnFami, err := escolherFamilia(ctx, loTx, pcNome, pcConv, llDono)
	if err != nil {
		return Usuario{}, err
	}

	var loGoog any
	if pcGoog != "" {
		loGoog = pcGoog
	}
	// a conta so nasce pela tela que mostra o aviso de privacidade: criar e consentir sao o mesmo ato
	loRes, err := loTx.ExecContext(ctx,
		`INSERT INTO usuarios (familia_id, nome, email, senha_hash, google_sub, consentiu_em) VALUES (?, ?, ?, ?, ?, ?)`,
		lnFami, pcNome, pcMail, pcHash, loGoog, time.Now())
	var loErMy *mysql.MySQLError
	if errors.As(err, &loErMy) && loErMy.Number == codigoDuplicadoSQL {
		return Usuario{}, ErrEmailEmUso
	}
	if err != nil {
		return Usuario{}, fmt.Errorf("criar usuario: %w", err)
	}
	lnUsua, _ := loRes.LastInsertId()

	if err := loTx.Commit(); err != nil {
		return Usuario{}, err
	}
	return m.usuarioPorID(ctx, lnUsua)
}

// escolherFamilia aplica a regra do cadastro: convite > dono assume a familia 1 > familia nova
func escolherFamilia(ctx context.Context, poTx *sql.Tx, pcNome, pcConv string, llDono bool) (int64, error) {
	var lnFami int64
	if strings.TrimSpace(pcConv) != "" {
		err := poTx.QueryRowContext(ctx, `SELECT id FROM familias WHERE codigo_convite = ?`,
			strings.ToUpper(strings.TrimSpace(pcConv))).Scan(&lnFami)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrConviteInvalido
		}
		return lnFami, err
	}

	// trava a familia 1 ANTES de contar: dois cadastros simultaneos nao caem os dois nela
	var lnExis int64
	errF := poTx.QueryRowContext(ctx, `SELECT id FROM familias WHERE id = 1 FOR UPDATE`).Scan(&lnExis)
	var lnUsua int
	if err := poTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM usuarios`).Scan(&lnUsua); err != nil {
		return 0, err
	}
	if lnUsua == 0 && errF == nil && llDono {
		return 1, nil
	}
	return criarFamilia(ctx, poTx, "Família de "+primeiroNome(pcNome))
}

// EntrarComGoogle acha ou cria o usuario de uma conta Google com e-mail verificado.
// Ordem: mesma conta Google ja ligada > mesmo e-mail (liga a conta; o Google garantiu que a
// pessoa e dona do e-mail) > usuario novo, com a mesma regra de familia do cadastro.
// llCria diz se a pessoa aceitou o aviso de privacidade neste fluxo: sem ele, quem ja tem conta
// entra normalmente e quem nao tem recebe ErrSemAceite em vez de ganhar uma conta sem consentir.
func (m *MySQL) EntrarComGoogle(ctx context.Context, pcGoog, pcMail, pcNome, pcConv string, llDono, llCria bool) (Usuario, error) {
	var lnID int64
	err := m.db.QueryRowContext(ctx, `SELECT id FROM usuarios WHERE google_sub = ?`, pcGoog).Scan(&lnID)
	if err == nil {
		return m.usuarioPorID(ctx, lnID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, err
	}

	err = m.db.QueryRowContext(ctx, `SELECT id FROM usuarios WHERE email = ?`, pcMail).Scan(&lnID)
	if err == nil {
		if _, err := m.db.ExecContext(ctx, `UPDATE usuarios SET google_sub = ? WHERE id = ?`, pcGoog, lnID); err != nil {
			return Usuario{}, err
		}
		return m.usuarioPorID(ctx, lnID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, err
	}
	if !llCria {
		return Usuario{}, ErrSemAceite
	}
	return m.criarUsuario(ctx, pcNome, pcMail, "", pcGoog, pcConv, llDono)
}

func primeiroNome(pcNome string) string {
	if laPart := strings.Fields(pcNome); len(laPart) > 0 {
		return laPart[0]
	}
	return "nova família"
}

func criarFamilia(ctx context.Context, poTx *sql.Tx, pcNome string) (int64, error) {
	lcConv, err := gerarConvite()
	if err != nil {
		return 0, err
	}
	loRes, err := poTx.ExecContext(ctx,
		`INSERT INTO familias (nome, codigo_convite) VALUES (?, ?)`, pcNome, lcConv)
	if err != nil {
		return 0, fmt.Errorf("criar familia: %w", err)
	}
	lnFami, _ := loRes.LastInsertId()

	for _, loCate := range categoriasIniciais {
		if _, err := poTx.ExecContext(ctx,
			`INSERT INTO categorias (familia_id, nome, cor) VALUES (?, ?, ?)`, lnFami, loCate.nome, loCate.cor); err != nil {
			return 0, fmt.Errorf("categorias iniciais: %w", err)
		}
	}
	return lnFami, nil
}

// SenhaDoEmail devolve o usuario e o hash da senha para conferir no login
func (m *MySQL) SenhaDoEmail(ctx context.Context, pcMail string) (Usuario, string, error) {
	var (
		lnID   int64
		lcHash string
	)
	err := m.db.QueryRowContext(ctx, `SELECT id, senha_hash FROM usuarios WHERE email = ?`, pcMail).Scan(&lnID, &lcHash)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, "", ErrNaoEncontrado
	}
	if err != nil {
		return Usuario{}, "", err
	}
	loUsua, err := m.usuarioPorID(ctx, lnID)
	return loUsua, lcHash, err
}

func (m *MySQL) usuarioPorID(ctx context.Context, pnID int64) (Usuario, error) {
	var loUsua Usuario
	err := m.db.QueryRowContext(ctx, `
		SELECT u.id, u.familia_id, u.nome, u.email, f.nome, f.codigo_convite, u.consentiu_em, u.senha_hash <> ''
		FROM usuarios u JOIN familias f ON f.id = u.familia_id
		WHERE u.id = ?`, pnID).
		Scan(&loUsua.ID, &loUsua.FamiliaID, &loUsua.Nome, &loUsua.Email, &loUsua.FamiliaNome, &loUsua.Convite,
			&loUsua.ConsentiuEm, &loUsua.TemSenha)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrNaoEncontrado
	}
	return loUsua, err
}

// CriarSessao grava o hash do token; o token em si so existe no cookie do navegador
func (m *MySQL) CriarSessao(ctx context.Context, pnUsua int64, pcHash string, pdExpi time.Time) error {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO sessoes (token_hash, usuario_id, expira_em) VALUES (?, ?, ?)`, pcHash, pnUsua, pdExpi)
	return err
}

// Sessao devolve o dono de uma sessao valida
func (m *MySQL) Sessao(ctx context.Context, pcHash string) (Usuario, error) {
	var lnUsua int64
	err := m.db.QueryRowContext(ctx,
		`SELECT usuario_id FROM sessoes WHERE token_hash = ? AND expira_em > ?`, pcHash, time.Now()).Scan(&lnUsua)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrSessaoExpirada
	}
	if err != nil {
		return Usuario{}, err
	}
	m.db.ExecContext(ctx, `UPDATE usuarios SET ultimo_acesso = ? WHERE id = ?
		AND (ultimo_acesso IS NULL OR ultimo_acesso < ?)`, time.Now(), lnUsua, time.Now().Add(-time.Hour))
	return m.usuarioPorID(ctx, lnUsua)
}

// ApagarSessao e o logout; aproveita para limpar as expiradas de todo mundo
func (m *MySQL) ApagarSessao(ctx context.Context, pcHash string) error {
	if _, err := m.db.ExecContext(ctx, `DELETE FROM sessoes WHERE token_hash = ?`, pcHash); err != nil {
		return err
	}
	_, err := m.db.ExecContext(ctx, `DELETE FROM sessoes WHERE expira_em < ?`, time.Now())
	return err
}

// CriarRedefinicao guarda o hash do token de nova senha. Vale so o ultimo link pedido; aproveita
// para limpar os vencidos de todo mundo.
func (m *MySQL) CriarRedefinicao(ctx context.Context, pnUsua int64, pcHash string, pdExpi time.Time) error {
	loTx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer loTx.Rollback()
	if _, err := loTx.ExecContext(ctx, `DELETE FROM redefinicoes_senha WHERE usuario_id = ? OR expira_em < ?`,
		pnUsua, time.Now()); err != nil {
		return err
	}
	if _, err := loTx.ExecContext(ctx,
		`INSERT INTO redefinicoes_senha (token_hash, usuario_id, expira_em) VALUES (?, ?, ?)`,
		pcHash, pnUsua, pdExpi); err != nil {
		return err
	}
	return loTx.Commit()
}

// RedefinirSenha troca a senha (pcSenh ja e o bcrypt) de quem tem o token cujo hash e pcHash.
// O token vale uma vez e todas as sessoes abertas caem: quem troca a senha pode estar tirando
// alguem de dentro da conta.
func (m *MySQL) RedefinirSenha(ctx context.Context, pcHash, pcSenh string) (Usuario, error) {
	loTx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return Usuario{}, err
	}
	defer loTx.Rollback()

	var lnUsua int64
	// FOR UPDATE: dois cliques no mesmo link nao trocam a senha duas vezes
	err = loTx.QueryRowContext(ctx, `SELECT usuario_id FROM redefinicoes_senha
		WHERE token_hash = ? AND expira_em > ? FOR UPDATE`, pcHash, time.Now()).Scan(&lnUsua)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrLinkInvalido
	}
	if err != nil {
		return Usuario{}, err
	}
	if _, err := loTx.ExecContext(ctx, `UPDATE usuarios SET senha_hash = ? WHERE id = ?`, pcSenh, lnUsua); err != nil {
		return Usuario{}, err
	}
	if _, err := loTx.ExecContext(ctx, `DELETE FROM redefinicoes_senha WHERE usuario_id = ?`, lnUsua); err != nil {
		return Usuario{}, err
	}
	if _, err := loTx.ExecContext(ctx, `DELETE FROM sessoes WHERE usuario_id = ?`, lnUsua); err != nil {
		return Usuario{}, err
	}
	if err := loTx.Commit(); err != nil {
		return Usuario{}, err
	}
	return m.usuarioPorID(ctx, lnUsua)
}

// Membros lista quem participa da familia
func (m *MySQL) Membros(ctx context.Context, pnFami int64) ([]Usuario, error) {
	loRows, err := m.db.QueryContext(ctx,
		`SELECT id, nome, email FROM usuarios WHERE familia_id = ? ORDER BY criado_em`, pnFami)
	if err != nil {
		return nil, err
	}
	defer loRows.Close()

	laUsua := []Usuario{}
	for loRows.Next() {
		loUsua := Usuario{FamiliaID: pnFami}
		if err := loRows.Scan(&loUsua.ID, &loUsua.Nome, &loUsua.Email); err != nil {
			return nil, err
		}
		laUsua = append(laUsua, loUsua)
	}
	return laUsua, loRows.Err()
}

// FamiliaDoConvite devolve so o nome da familia do codigo: a tela mostra em qual familia a
// pessoa vai entrar antes de ela confirmar (link de convite de golpista vira visivel)
func (m *MySQL) FamiliaDoConvite(ctx context.Context, pcConv string) (string, error) {
	var lcNome string
	err := m.db.QueryRowContext(ctx, `SELECT nome FROM familias WHERE codigo_convite = ?`,
		strings.ToUpper(strings.TrimSpace(pcConv))).Scan(&lcNome)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrConviteInvalido
	}
	return lcNome, err
}

// NovoConvite troca o codigo da familia: o link antigo para de funcionar
func (m *MySQL) NovoConvite(ctx context.Context, pnFami int64) (string, error) {
	lcConv, err := gerarConvite()
	if err != nil {
		return "", err
	}
	_, err = m.db.ExecContext(ctx, `UPDATE familias SET codigo_convite = ? WHERE id = ?`, lcConv, pnFami)
	return lcConv, err
}
