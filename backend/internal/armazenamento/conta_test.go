package armazenamento

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
)

func TestIntegracaoApagarConta(t *testing.T) {
	loRepo := abrirTeste(t)
	ctx := context.Background()
	lcMail := fmt.Sprintf("apaga-%d@jarvis.local", time.Now().UnixNano())

	// uma familia com duas pessoas e de tudo um pouco, e uma vizinha que nao pode ser tocada
	loDona, err := loRepo.Cadastrar(ctx, "Dona", lcMail, "hash", "", false)
	if err != nil {
		t.Fatal(err)
	}
	loConv, err := loRepo.Cadastrar(ctx, "Convidado", "c-"+lcMail, "hash", loDona.Convite, false)
	if err != nil {
		t.Fatal(err)
	}
	loVizi, err := loRepo.Cadastrar(ctx, "Vizinha", "v-"+lcMail, "hash", "", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // se o teste parar no meio, nao deixa lixo para a proxima execucao
		for _, loUsua := range []Usuario{loConv, loDona, loVizi} {
			loRepo.ApagarConta(context.Background(), loUsua.ID)
		}
	})

	if loDona.ConsentiuEm == nil || time.Since(*loDona.ConsentiuEm) > time.Hour {
		t.Errorf("o cadastro tem que registrar o consentimento agora, veio %v", loDona.ConsentiuEm)
	}
	if !loDona.TemSenha {
		t.Error("conta criada com senha saiu como sem senha")
	}
	if loConv.FamiliaID != loDona.FamiliaID || loVizi.FamiliaID == loDona.FamiliaID {
		t.Fatalf("familias: dona %d, convidado %d, vizinha %d", loDona.FamiliaID, loConv.FamiliaID, loVizi.FamiliaID)
	}

	loFami := loRepo.Familia(loDona.FamiliaID)
	laCate, err := loFami.ListarCategorias(ctx)
	if err != nil || len(laCate) == 0 {
		t.Fatalf("categorias iniciais: %v", err)
	}
	lnCate := laCate[0].ID

	ldDia := time.Date(1998, 5, 10, 0, 0, 0, 0, time.Local)
	laTran := []financas.Transacao{
		{Data: ldDia, Descricao: "MERCADO DA ESQUINA", Valor: -12345, Tipo: financas.Debito, Fonte: "teste", CategoriaID: &lnCate},
		{Data: ldDia, Descricao: "PADARIA", Valor: -990, Tipo: financas.Debito, Fonte: "teste"},
	}
	if _, _, err := loFami.InserirLote(ctx, laTran); err != nil {
		t.Fatal(err)
	}
	if _, err := loFami.CriarRegra(ctx, financas.RegraCategoria{Padrao: "MERCADO", CategoriaID: lnCate}); err != nil {
		t.Fatal(err)
	}
	if _, err := loFami.CriarAtivo(ctx, financas.Ativo{Nome: "Caixinha", Tipo: "caixinha", Moeda: "BRL", Saldo: 5000}); err != nil {
		t.Fatal(err)
	}
	if err := loFami.RegistrarImportacao(ctx, &financas.Importacao{Arquivo: "fatura.csv", Fonte: "csv"}); err != nil {
		t.Fatal(err)
	}
	// uma parcela repetida apagada deixa o hash guardado: tambem e dado da familia
	laList, err := loFami.Listar(ctx, financas.Filtro{Busca: "PADARIA"})
	if err != nil || len(laList) != 1 {
		t.Fatalf("listar: %v (%d)", err, len(laList))
	}
	if _, err := loFami.ApagarTransacoes(ctx, []int64{laList[0].ID}); err != nil {
		t.Fatal(err)
	}
	if err := loFami.SalvarSaldoInicial(ctx, "Nubank Cartão", 5); err != nil {
		t.Fatal(err)
	}
	if err := loRepo.CriarSessao(ctx, loDona.ID, "hash-sessao-"+lcMail, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := loRepo.RegistrarUsoIA(ctx, loDona.ID, 1500); err != nil {
		t.Fatal(err)
	}
	if err := loRepo.CriarRedefinicao(ctx, loDona.ID, "hash-redef-"+lcMail, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	loVizF := loRepo.Familia(loVizi.FamiliaID)
	if _, _, err := loVizF.InserirLote(ctx, laTran[:1]); err != nil {
		t.Fatal(err)
	}

	contar := func(pcSQL string, paArgs ...any) int {
		t.Helper()
		var lnQtde int
		if err := loRepo.db.QueryRowContext(ctx, pcSQL, paArgs...).Scan(&lnQtde); err != nil {
			t.Fatalf("%s: %v", pcSQL, err)
		}
		return lnQtde
	}
	// tudo o que guarda dado da familia; tabela nova com familia_id entra aqui e no ApagarConta
	laDaFamilia := []string{
		`SELECT COUNT(*) FROM transacoes WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM transacoes_removidas WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM faturas_ajuste WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM regras_categoria WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM categorias WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM importacoes WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM ativos WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM ativos_historico h JOIN ativos a ON a.id = h.ativo_id WHERE a.familia_id = ?`,
		`SELECT COUNT(*) FROM usuarios WHERE familia_id = ?`,
		`SELECT COUNT(*) FROM familias WHERE id = ?`,
	}
	for _, lcSQL := range laDaFamilia {
		if contar(lcSQL, loDona.FamiliaID) == 0 {
			t.Fatalf("preparo do teste incompleto, nada em: %s", lcSQL)
		}
	}

	// 1) sai o convidado: a familia segue inteira, porque os dados tambem sao da dona
	llFami, err := loRepo.ApagarConta(ctx, loConv.ID)
	if err != nil || llFami {
		t.Fatalf("convidado: familia apagada = %v, erro = %v", llFami, err)
	}
	if lnTran := contar(laDaFamilia[0], loDona.FamiliaID); lnTran != 1 {
		t.Errorf("sairam lancamentos junto com o convidado: sobrou %d", lnTran)
	}
	if lnUsua := contar(`SELECT COUNT(*) FROM usuarios WHERE id = ?`, loConv.ID); lnUsua != 0 {
		t.Error("o convidado continuou cadastrado")
	}

	// 2) sai a dona, a ultima: nao sobra nada da familia nem dela
	llFami, err = loRepo.ApagarConta(ctx, loDona.ID)
	if err != nil || !llFami {
		t.Fatalf("dona: familia apagada = %v, erro = %v", llFami, err)
	}
	for _, lcSQL := range laDaFamilia {
		if lnSobr := contar(lcSQL, loDona.FamiliaID); lnSobr != 0 {
			t.Errorf("sobrou %d depois de apagar a conta: %s", lnSobr, lcSQL)
		}
	}
	for _, lcSQL := range []string{
		`SELECT COUNT(*) FROM sessoes WHERE usuario_id = ?`,
		`SELECT COUNT(*) FROM uso_ia WHERE usuario_id = ?`,
		`SELECT COUNT(*) FROM redefinicoes_senha WHERE usuario_id = ?`,
	} {
		if lnSobr := contar(lcSQL, loDona.ID); lnSobr != 0 {
			t.Errorf("sobrou %d da dona: %s", lnSobr, lcSQL)
		}
	}

	// a vizinha nao perdeu nada
	if lnTran := contar(laDaFamilia[0], loVizi.FamiliaID); lnTran != 1 {
		t.Errorf("a familia vizinha ficou com %d lancamentos, esperado 1", lnTran)
	}
	if _, err := loRepo.usuarioPorID(ctx, loVizi.ID); err != nil {
		t.Errorf("a vizinha sumiu: %v", err)
	}

	// 3) apagar de novo (duplo clique, sessao velha) nao e erro interno
	if _, err := loRepo.ApagarConta(ctx, loDona.ID); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("segunda vez: %v", err)
	}
}
