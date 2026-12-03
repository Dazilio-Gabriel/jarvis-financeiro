package armazenamento

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/migrations"
)

// Teste de integracao: roda contra um MySQL de verdade (o schema e aplicado pelo proprio Migrar).
// Sem JARVIS_TEST_DSN ele e pulado, para o go test local nao depender de banco.
// Na CI o workflow sobe um MySQL 8.4 e preenche a variavel.
func abrirTeste(t *testing.T) *MySQL {
	t.Helper()
	lcDSN := os.Getenv("JARVIS_TEST_DSN")
	if lcDSN == "" {
		t.Skip("JARVIS_TEST_DSN vazio: teste de integracao pulado")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()

	loRepo, err := Abrir(ctx, lcDSN)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loRepo.Migrar(ctx, migrations.Arquivos); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		loRepo.Familia(1).ApagarFonte(context.Background(), "teste")
		loRepo.Fechar()
	})
	if _, err := loRepo.Familia(1).ApagarFonte(ctx, "teste"); err != nil {
		t.Fatal(err)
	}
	return loRepo
}

// 1999 deixa o teste isolado de qualquer dado que ja esteja no banco
func dia(pnDia int) time.Time {
	return time.Date(1999, 3, pnDia, 0, 0, 0, 0, time.Local)
}

func TestIntegracaoLoteResumoEBusca(t *testing.T) {
	loFami := abrirTeste(t).Familia(1)
	ctx := context.Background()

	laCate, err := loFami.ListarCategorias(ctx)
	if err != nil || len(laCate) == 0 {
		t.Fatalf("categorias da migration nao encontradas: %v", err)
	}
	lnCate := laCate[0].ID

	laTran := []financas.Transacao{
		{Data: dia(1), Descricao: "SALARIO", Valor: 500000, Tipo: financas.Credito, Fonte: "teste"},
		{Data: dia(2), Descricao: "IFOOD *A", Valor: -4590, Tipo: financas.Debito, Fonte: "teste", CategoriaID: &lnCate},
		{Data: dia(3), Descricao: "IFOOD *B", Valor: -1010, Tipo: financas.Debito, Fonte: "teste", CategoriaID: &lnCate},
		{Data: dia(4), Descricao: "UBER", Valor: -2000, Tipo: financas.Debito, Fonte: "teste"},
	}

	lnInse, lnDupl, err := loFami.InserirLote(ctx, laTran)
	if err != nil {
		t.Fatal(err)
	}
	if lnInse != 4 || lnDupl != 0 {
		t.Fatalf("primeira carga: %d inseridas, %d duplicadas", lnInse, lnDupl)
	}

	// reimportar o mesmo lote e o caso real de usuario subindo o extrato duas vezes
	lnInse, lnDupl, err = loFami.InserirLote(ctx, laTran)
	if err != nil {
		t.Fatal(err)
	}
	if lnInse != 0 || lnDupl != 4 {
		t.Errorf("reimportacao: %d inseridas, %d duplicadas; esperado 0 e 4", lnInse, lnDupl)
	}

	loResu, err := loFami.Resumo(ctx, dia(1), dia(31))
	if err != nil {
		t.Fatal(err)
	}
	if loResu.Entradas != 500000 || loResu.Saidas != 7600 || loResu.Saldo != 492400 || loResu.Transacoes != 4 {
		t.Errorf("resumo = %+v", loResu)
	}
	if len(loResu.PorCategoria) != 2 || loResu.PorCategoria[0].Total != 5600 {
		t.Errorf("por categoria = %+v (esperado a categoria com R$ 56,00 primeiro)", loResu.PorCategoria)
	}

	laAcha, err := loFami.Listar(ctx, financas.Filtro{De: dia(1), Ate: dia(31), Busca: "ifood"})
	if err != nil {
		t.Fatal(err)
	}
	if len(laAcha) != 2 || laAcha[0].Descricao != "IFOOD *B" {
		t.Errorf("busca ifood = %+v (esperado 2, mais recente primeiro)", laAcha)
	}

	// compra de outubro na fatura de novembro: conta em novembro por fatura, em outubro por compra
	ldOutu := time.Date(1998, 10, 20, 0, 0, 0, 0, time.Local)
	ldNove := time.Date(1998, 11, 1, 0, 0, 0, 0, time.Local)
	if _, _, err := loFami.InserirLote(ctx, []financas.Transacao{
		{Data: ldOutu, MesRef: ldNove, Descricao: "FATURA", Valor: -1234, Tipo: financas.Debito, Fonte: "teste"},
	}); err != nil {
		t.Fatal(err)
	}
	loFatu, _ := loFami.Resumo(ctx, ldNove, ldNove.AddDate(0, 1, -1))
	loComp, _ := loFami.PorCompra().Resumo(ctx, ldNove, ldNove.AddDate(0, 1, -1))
	loCoOu, _ := loFami.PorCompra().Resumo(ctx, ldOutu.AddDate(0, 0, -19), ldNove.AddDate(0, 0, -1))
	if loFatu.Saidas != 1234 || loComp.Saidas != 0 || loCoOu.Saidas != 1234 {
		t.Errorf("visao fatura nov = %d, compra nov = %d, compra out = %d", loFatu.Saidas, loComp.Saidas, loCoOu.Saidas)
	}

	// SQL injection classico em todo campo de texto que vai ao banco: tudo vai como parametro (?),
	// entao o banco trata como texto. A tabela tem que continuar la e a busca nao pode trazer tudo.
	for _, lcAtaq := range []string{
		`' OR 1=1 -- %`,
		`'; DROP TABLE transacoes; --`,
		`" OR ""="`,
		`%' UNION SELECT id, email FROM usuarios -- `,
	} {
		laAcha, err := loFami.Listar(ctx, financas.Filtro{Busca: lcAtaq})
		if err != nil {
			t.Errorf("busca %q quebrou a consulta: %v", lcAtaq, err)
		}
		if len(laAcha) != 0 {
			t.Errorf("busca %q devolveu %d linhas: a injecao funcionou", lcAtaq, len(laAcha))
		}
	}
	if _, _, err := loFami.InserirLote(ctx, []financas.Transacao{
		{Data: dia(9), Descricao: `Robert'); DROP TABLE transacoes;--`, Valor: -1, Tipo: financas.Debito, Fonte: "teste"},
	}); err != nil {
		t.Fatal(err)
	}
	if lnTota, err := loFami.Contar(ctx, financas.Filtro{De: dia(1), Ate: dia(31)}); err != nil || lnTota != 5 {
		t.Errorf("depois das tentativas de injecao: %d transacoes, err %v (tabela sumiu?)", lnTota, err)
	}
}

func TestIntegracaoFamiliasIsoladasESessao(t *testing.T) {
	loRepo := abrirTeste(t)
	ctx := context.Background()

	lcMail := fmt.Sprintf("teste-%d@jarvis.local", time.Now().UnixNano())

	// em banco vazio o primeiro cadastro assume a familia 1; o segundo sempre ganha familia nova
	loPrim, err := loRepo.Cadastrar(ctx, "Primeiro", "p-"+lcMail, "hash-qualquer", "", true)
	if err != nil {
		t.Fatal(err)
	}
	loUsua, err := loRepo.Cadastrar(ctx, "Teste Isolamento", lcMail, "hash-qualquer", "", true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, loUs := range []Usuario{loPrim, loUsua} {
			loRepo.db.Exec(`DELETE FROM usuarios WHERE id = ?`, loUs.ID)
			if loUs.FamiliaID != 1 {
				loRepo.db.Exec(`DELETE FROM transacoes WHERE familia_id = ?`, loUs.FamiliaID)
				loRepo.db.Exec(`DELETE FROM regras_categoria WHERE familia_id = ?`, loUs.FamiliaID)
				loRepo.db.Exec(`DELETE FROM categorias WHERE familia_id = ?`, loUs.FamiliaID)
				loRepo.db.Exec(`DELETE FROM familias WHERE id = ?`, loUs.FamiliaID)
			}
		}
	})
	if loUsua.FamiliaID == 1 {
		t.Fatal("segundo cadastro sem convite caiu na familia 1")
	}

	if lcNome, err := loRepo.FamiliaDoConvite(ctx, strings.ToLower(loUsua.Convite)); err != nil || lcNome != loUsua.FamiliaNome {
		t.Errorf("FamiliaDoConvite = %q, %v", lcNome, err)
	}

	// com o convite, entra na familia de quem convidou
	loConv, err := loRepo.Cadastrar(ctx, "Convidado", "c-"+lcMail, "x", loUsua.Convite, false)
	if err != nil || loConv.FamiliaID != loUsua.FamiliaID {
		t.Errorf("convite: %+v, %v", loConv, err)
	}
	t.Cleanup(func() { loRepo.db.Exec(`DELETE FROM usuarios WHERE id = ?`, loConv.ID) })

	if _, err := loRepo.Cadastrar(ctx, "Outro", lcMail, "x", "", false); !errors.Is(err, ErrEmailEmUso) {
		t.Errorf("e-mail repetido: err = %v", err)
	}
	if _, err := loRepo.Cadastrar(ctx, "Outro", "x"+lcMail, "x", "NAOEXISTE1", false); !errors.Is(err, ErrConviteInvalido) {
		t.Errorf("convite invalido: err = %v", err)
	}

	// dado da familia 1 nao pode aparecer para a familia nova, nem por busca, nem no resumo
	loFam1 := loRepo.Familia(1)
	loNova := loRepo.Familia(loUsua.FamiliaID)
	if _, _, err := loFam1.InserirLote(ctx, []financas.Transacao{
		{Data: dia(5), Descricao: "SEGREDO DA FAMILIA 1", Valor: -9999, Tipo: financas.Debito, Fonte: "teste"},
	}); err != nil {
		t.Fatal(err)
	}
	laAcha, _ := loNova.Listar(ctx, financas.Filtro{Busca: "SEGREDO"})
	loResu, _ := loNova.Resumo(ctx, dia(1), dia(31))
	if len(laAcha) != 0 || loResu.Transacoes != 0 {
		t.Errorf("familia nova enxergou dado da familia 1: %d transacoes, resumo %+v", len(laAcha), loResu)
	}

	// categoria de outra familia nao pode ser usada nem por id
	laCat1, _ := loFam1.ListarCategorias(ctx)
	if _, err := loNova.CriarRegra(ctx, financas.RegraCategoria{Padrao: "X", CategoriaID: laCat1[0].ID}); !errors.Is(err, ErrCategoriaAlheia) {
		t.Errorf("regra com categoria alheia: err = %v", err)
	}
	lnAlhe := laCat1[0].ID
	loTran := financas.Transacao{Data: dia(6), Descricao: "X", Valor: -1, Tipo: financas.Debito, Fonte: "teste", CategoriaID: &lnAlhe}
	if err := loNova.Inserir(ctx, &loTran); !errors.Is(err, ErrCategoriaAlheia) {
		t.Errorf("lancamento com categoria alheia: err = %v", err)
	}
	laCatN, _ := loNova.ListarCategorias(ctx)
	if len(laCatN) != len(categoriasIniciais) {
		t.Errorf("familia nova com %d categorias, esperado %d iniciais", len(laCatN), len(categoriasIniciais))
	}

	// sessao: valida enquanto nao expira, some no logout
	if err := loRepo.CriarSessao(ctx, loUsua.ID, "h-valida-"+lcMail[:20], time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if loDono, err := loRepo.Sessao(ctx, "h-valida-"+lcMail[:20]); err != nil || loDono.ID != loUsua.ID {
		t.Errorf("sessao valida: %+v, %v", loDono, err)
	}
	loRepo.CriarSessao(ctx, loUsua.ID, "h-vencida-"+lcMail[:20], time.Now().Add(-time.Hour))
	if _, err := loRepo.Sessao(ctx, "h-vencida-"+lcMail[:20]); !errors.Is(err, ErrSessaoExpirada) {
		t.Errorf("sessao vencida aceita: %v", err)
	}
	loRepo.ApagarSessao(ctx, "h-valida-"+lcMail[:20])
	if _, err := loRepo.Sessao(ctx, "h-valida-"+lcMail[:20]); !errors.Is(err, ErrSessaoExpirada) {
		t.Errorf("sessao continuou valida depois do logout: %v", err)
	}
}

func TestIntegracaoGooglePainel(t *testing.T) {
	loRepo := abrirTeste(t)
	ctx := context.Background()
	lcMail := fmt.Sprintf("g-%d@jarvis.local", time.Now().UnixNano())

	loSenh, err := loRepo.Cadastrar(ctx, "Com Senha", lcMail, "hash", "", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		loRepo.db.Exec(`DELETE FROM usuarios WHERE id = ?`, loSenh.ID)
		loRepo.db.Exec(`DELETE FROM categorias WHERE familia_id = ?`, loSenh.FamiliaID)
		loRepo.db.Exec(`DELETE FROM familias WHERE id = ?`, loSenh.FamiliaID)
	})

	// mesmo e-mail verificado pelo Google: liga a conta existente em vez de criar outra
	loGoog, err := loRepo.EntrarComGoogle(ctx, "sub-"+lcMail, lcMail, "Outro Nome", "", false, false)
	if err != nil || loGoog.ID != loSenh.ID {
		t.Fatalf("Google com e-mail existente: %+v, %v", loGoog, err)
	}
	// segunda vez entra pelo sub, mesmo que o e-mail mude no Google
	loDeNo, err := loRepo.EntrarComGoogle(ctx, "sub-"+lcMail, "mudou-"+lcMail, "X", "", false, false)
	if err != nil || loDeNo.ID != loSenh.ID {
		t.Errorf("Google pelo sub: %+v, %v", loDeNo, err)
	}
	// Google que o sistema nunca viu, sem o aceite do aviso de privacidade: nao cria conta
	if _, err := loRepo.EntrarComGoogle(ctx, "sub-novo-"+lcMail, "novo-"+lcMail, "Novo", "", false, false); !errors.Is(err, ErrSemAceite) {
		t.Errorf("Google novo sem aceite: %v", err)
	}
	loNovo, err := loRepo.EntrarComGoogle(ctx, "sub-novo-"+lcMail, "novo-"+lcMail, "Novo", "", false, true)
	if err != nil || loNovo.TemSenha || loNovo.ConsentiuEm == nil {
		t.Errorf("Google novo com aceite: %+v, %v", loNovo, err)
	}
	t.Cleanup(func() { loRepo.ApagarConta(context.Background(), loNovo.ID) })

	// tres categorias novas com a mesma cor: a normalizacao da uma cor para cada
	loFami := loRepo.Familia(loSenh.FamiliaID)
	for _, lcNome := range []string{"IPTU", "Jogos", "Divida"} {
		if _, err := loFami.CriarCategoria(ctx, lcNome, "#0f9bb0"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := loRepo.NormalizarCores(ctx); err != nil {
		t.Fatal(err)
	}
	laCate, _ := loFami.ListarCategorias(ctx)
	loCore := map[string]string{}
	for _, loCate := range laCate {
		if lcOutr, llRepe := loCore[loCate.Cor]; llRepe {
			t.Errorf("%s e %s com a mesma cor %s", lcOutr, loCate.Nome, loCate.Cor)
		}
		loCore[loCate.Cor] = loCate.Nome
	}

	if err := loRepo.RegistrarUsoIA(ctx, loSenh.ID, 1500); err != nil {
		t.Fatal(err)
	}
	loRepo.RegistrarUsoIA(ctx, loSenh.ID, 500)
	loPain, err := loRepo.PainelAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if loPain.Usuarios < 1 || loPain.ComGoogle < 1 || loPain.PerguntasHoje < 2 || loPain.TokensHoje < 2000 {
		t.Errorf("painel = %+v", loPain)
	}
}

func TestIntegracaoPatrimonio(t *testing.T) {
	loRepo := abrirTeste(t)
	ctx := context.Background()
	lcMail := fmt.Sprintf("pat-%d@jarvis.local", time.Now().UnixNano())
	loUsua, err := loRepo.Cadastrar(ctx, "Pat", lcMail, "h", "", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		loRepo.db.Exec(`DELETE FROM ativos WHERE familia_id = ?`, loUsua.FamiliaID)
		loRepo.db.Exec(`DELETE FROM usuarios WHERE id = ?`, loUsua.ID)
		loRepo.db.Exec(`DELETE FROM categorias WHERE familia_id = ?`, loUsua.FamiliaID)
		loRepo.db.Exec(`DELETE FROM familias WHERE id = ?`, loUsua.FamiliaID)
	})
	loFami := loRepo.Familia(loUsua.FamiliaID)

	lnCaix, err := loFami.CriarAtivo(ctx, financas.Ativo{Nome: "Caixinha viagem", Tipo: "caixinha", Moeda: "BRL", Saldo: 150000})
	if err != nil {
		t.Fatal(err)
	}
	lnDola, err := loFami.CriarAtivo(ctx, financas.Ativo{Nome: "Conta dólar", Tipo: "conta", Moeda: "USD", Saldo: 50000})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loFami.CriarAtivo(ctx, financas.Ativo{Nome: "X", Tipo: "conta", Moeda: "GBP"}); !errors.Is(err, financas.ErrAtivoInvalido) {
		t.Errorf("moeda invalida aceita: %v", err)
	}
	if err := loFami.AtualizarSaldo(ctx, lnCaix, 175000); err != nil {
		t.Fatal(err)
	}
	if err := loFami.AtualizarSaldo(ctx, lnCaix, 175000); err != nil { // mesmo saldo: nao e "nao encontrado"
		t.Errorf("saldo igual: %v", err)
	}

	laAtiv, _ := loFami.ListarAtivos(ctx)
	if len(laAtiv) != 2 {
		t.Fatalf("ativos = %+v", laAtiv)
	}
	laPont, _ := loFami.HistoricoAtivos(ctx, time.Time{})
	if len(laPont) != 4 { // 2 criacoes + 2 atualizacoes
		t.Errorf("historico com %d pontos, esperado 4", len(laPont))
	}

	// outra familia nao le, nao altera e nao apaga
	loOutr := loRepo.Familia(1)
	laDela, _ := loOutr.ListarAtivos(ctx)
	for _, loAtiv := range laDela {
		if loAtiv.ID == lnCaix || loAtiv.ID == lnDola {
			t.Error("familia 1 enxergou ativo de outra familia")
		}
	}
	if err := loOutr.AtualizarSaldo(ctx, lnDola, 1); !errors.Is(err, ErrAtivoNaoEncontrado) {
		t.Errorf("outra familia alterou o saldo: %v", err)
	}
	if err := loOutr.ApagarAtivo(ctx, lnDola); !errors.Is(err, ErrAtivoNaoEncontrado) {
		t.Errorf("outra familia apagou o ativo: %v", err)
	}
	if err := loOutr.ConfigurarAtivo(ctx, financas.Ativo{ID: lnCaix, Nome: "roubada"}); !errors.Is(err, ErrAtivoNaoEncontrado) {
		t.Errorf("outra familia renomeou a caixinha: %v", err)
	}
	if _, err := loOutr.Movimentar(ctx, lnCaix, -1); !errors.Is(err, ErrAtivoNaoEncontrado) {
		t.Errorf("outra familia resgatou da caixinha: %v", err)
	}
	if err := loFami.ApagarAtivo(ctx, lnDola); err != nil {
		t.Fatal(err)
	}

	// caixinha: meta, % do CDI, guardar e resgatar
	loConf := financas.Ativo{ID: lnCaix, Nome: "Viagem Europa", Meta: 1000000, RendeCDI: 100}
	if err := loFami.ConfigurarAtivo(ctx, loConf); err != nil {
		t.Fatal(err)
	}
	if err := loFami.ConfigurarAtivo(ctx, loConf); err != nil { // nada mudou: nao e "nao encontrado"
		t.Errorf("config igual: %v", err)
	}
	if lnSald, err := loFami.Movimentar(ctx, lnCaix, 25000); err != nil || lnSald != 200000 {
		t.Errorf("guardar R$ 250: saldo %d, %v", lnSald, err)
	}
	if _, err := loFami.Movimentar(ctx, lnCaix, -200001); !errors.Is(err, ErrSaldoInsuficiente) {
		t.Errorf("resgate maior que o saldo: %v", err)
	}
	if lnSald, err := loFami.Movimentar(ctx, lnCaix, -50000); err != nil || lnSald != 150000 {
		t.Errorf("resgatar R$ 500: saldo %d, %v", lnSald, err)
	}
	laAtiv, _ = loFami.ListarAtivos(ctx)
	if len(laAtiv) != 1 || laAtiv[0].Nome != "Viagem Europa" || laAtiv[0].Meta != 1000000 ||
		laAtiv[0].RendeCDI != 100 || laAtiv[0].Saldo != 150000 {
		t.Errorf("caixinha depois de configurar e movimentar = %+v", laAtiv)
	}
	if laPont, _ = loFami.HistoricoAtivos(ctx, time.Time{}); len(laPont) != 5 { // 3 da caixinha + 2 movimentos
		t.Errorf("historico com %d pontos, esperado 5", len(laPont))
	}
}

func TestIntegracaoRedefinirSenha(t *testing.T) {
	loRepo := abrirTeste(t)
	ctx := context.Background()
	lcMail := fmt.Sprintf("r-%d@jarvis.local", time.Now().UnixNano())

	loUsua, err := loRepo.Cadastrar(ctx, "Redefine", lcMail, "hash-antigo", "", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		loRepo.db.Exec(`DELETE FROM usuarios WHERE id = ?`, loUsua.ID)
		loRepo.db.Exec(`DELETE FROM categorias WHERE familia_id = ?`, loUsua.FamiliaID)
		loRepo.db.Exec(`DELETE FROM familias WHERE id = ?`, loUsua.FamiliaID)
	})
	lcSess := "s-" + lcMail[:20]
	if err := loRepo.CriarSessao(ctx, loUsua.ID, lcSess, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	// vencido nao vale; pedir de novo invalida o link anterior
	if err := loRepo.CriarRedefinicao(ctx, loUsua.ID, "venc-"+lcMail[:20], time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := loRepo.RedefinirSenha(ctx, "venc-"+lcMail[:20], "x"); !errors.Is(err, ErrLinkInvalido) {
		t.Errorf("link vencido aceito: %v", err)
	}
	loRepo.CriarRedefinicao(ctx, loUsua.ID, "prim-"+lcMail[:20], time.Now().Add(time.Hour))
	loRepo.CriarRedefinicao(ctx, loUsua.ID, "segu-"+lcMail[:20], time.Now().Add(time.Hour))
	if _, err := loRepo.RedefinirSenha(ctx, "prim-"+lcMail[:20], "x"); !errors.Is(err, ErrLinkInvalido) {
		t.Errorf("link anterior continuou valendo: %v", err)
	}

	loDono, err := loRepo.RedefinirSenha(ctx, "segu-"+lcMail[:20], "hash-novo")
	if err != nil || loDono.ID != loUsua.ID {
		t.Fatalf("redefinir: %+v, %v", loDono, err)
	}
	if _, lcHash, _ := loRepo.SenhaDoEmail(ctx, lcMail); lcHash != "hash-novo" {
		t.Errorf("senha gravada = %q", lcHash)
	}
	if _, err := loRepo.Sessao(ctx, lcSess); !errors.Is(err, ErrSessaoExpirada) {
		t.Errorf("sessao de antes da troca continuou valendo: %v", err)
	}
	if _, err := loRepo.RedefinirSenha(ctx, "segu-"+lcMail[:20], "de-novo"); !errors.Is(err, ErrLinkInvalido) {
		t.Errorf("link usado duas vezes: %v", err)
	}
}

// parcela repetida apagada na tela nao pode voltar quando o mesmo arquivo for importado de novo
func TestIntegracaoApagarParcelaRepetida(t *testing.T) {
	loRepo := abrirTeste(t)
	loFami := loRepo.Familia(1)
	ctx := context.Background()
	ldAbri := time.Date(1999, 4, 1, 0, 0, 0, 0, time.Local)

	laTran := []financas.Transacao{
		{Data: dia(5), MesRef: ldAbri, Descricao: "MERCADO*MERCADOLIVRE - Parcela 3/12", Valor: -40597, Tipo: financas.Debito, Fonte: "teste"},
		{Data: dia(5), MesRef: ldAbri, Descricao: "MERCADO*MERCADOLIVRE - Parcela 3/12", Valor: -40597, Tipo: financas.Debito, Fonte: "teste"},
		{Data: dia(6), MesRef: ldAbri, Descricao: "PADARIA PAO QUENTE", Valor: -1200, Tipo: financas.Debito, Fonte: "teste"},
	}
	laTran[0].GerarHash()
	laTran[1].GerarHashN(2) // como o importador grava a 2a linha identica do mesmo arquivo
	laTran[2].GerarHash()
	lcLimp := `DELETE FROM transacoes_removidas WHERE familia_id = 1 AND hash_externo IN (?, ?, ?)`
	limpar := func() {
		loRepo.db.ExecContext(context.Background(), lcLimp, laTran[0].HashExterno, laTran[1].HashExterno, laTran[2].HashExterno)
	}
	limpar()
	t.Cleanup(limpar)

	if lnInse, _, err := loFami.InserirLote(ctx, laTran); err != nil || lnInse != 3 {
		t.Fatalf("carga: %d inseridas, err %v", lnInse, err)
	}
	laParc, err := loFami.Listar(ctx, financas.Filtro{De: ldAbri, Ate: ldAbri.AddDate(0, 1, -1), Parceladas: true, SemLimite: true})
	if err != nil || len(laParc) != 2 {
		t.Fatalf("filtro de parceladas trouxe %d (err %v); esperado as 2 parcelas, sem a padaria", len(laParc), err)
	}
	laComp := financas.ComprasParceladas(laParc)
	if len(laComp) != 1 || laComp[0].Copias != 2 {
		t.Fatalf("compras = %+v; esperado 1 compra com a parcela repetida", laComp)
	}

	if lnApag, err := loRepo.Familia(2).ApagarTransacoes(ctx, laComp[0].Repetidas()); err != nil || lnApag != 0 {
		t.Errorf("outra familia apagou %d (err %v)", lnApag, err)
	}
	if lnApag, err := loFami.ApagarTransacoes(ctx, laComp[0].Repetidas()); err != nil || lnApag != 1 {
		t.Fatalf("apagadas %d (err %v); esperado 1", lnApag, err)
	}

	lnInse, lnDupl, err := loFami.InserirLote(ctx, laTran)
	if err != nil || lnInse != 0 || lnDupl != 3 {
		t.Errorf("reimportacao: %d inseridas, %d duplicadas (err %v); a apagada voltou?", lnInse, lnDupl, err)
	}
	if lnTota, _ := loFami.Contar(ctx, financas.Filtro{De: ldAbri, Ate: ldAbri.AddDate(0, 1, -1), Parceladas: true}); lnTota != 1 {
		t.Errorf("sobraram %d parcelas; esperado 1", lnTota)
	}
}

// fatura aberta importada de novo com a parcela em outra data: a conciliacao tira a copia, o
// pagamento nao vira renda, o estorno abate o gasto e a fatura fecha com a conta do banco
func TestIntegracaoConciliarFaturaENatureza(t *testing.T) {
	loRepo := abrirTeste(t)
	loFami := loRepo.Familia(1)
	ctx := context.Background()
	ldMarc := time.Date(1999, 3, 1, 0, 0, 0, 0, time.Local)
	ldAbri := time.Date(1999, 4, 1, 0, 0, 0, 0, time.Local)
	lcCart := "Teste Cartão"
	nova := func(pnDia int, pdMes time.Time, pcDesc string, pnValo int64, pcNatu string) financas.Transacao {
		loTipo := financas.Debito
		if pnValo > 0 {
			loTipo = financas.Credito
		}
		loTran := financas.Transacao{Data: dia(pnDia), MesRef: pdMes, Descricao: pcDesc, Valor: financas.Centavos(pnValo),
			Tipo: loTipo, Natureza: pcNatu, Conta: lcCart, Fonte: "teste"}
		loTran.GerarHash()
		return loTran
	}

	// marco: 100 de compra, pagos 90 -> sobram 10 para abril
	// abril (importada 2x): parcela 50 em dobro, compra 30, estorno 5, pagamento 10
	if _, _, err := loFami.InserirLote(ctx, []financas.Transacao{
		nova(2, ldMarc, "LOJA MARCO", -10000, ""),
		nova(3, ldMarc, "Pagamento recebido", 9000, financas.NatPagamento),
		nova(20, ldAbri, "LOJA X - Parcela 2/3", -5000, ""), // fatura futura: dia da compra
		nova(8, ldAbri, "LOJA X - Parcela 2/3", -5000, ""),  // a mesma, ja na fatura aberta
		nova(9, ldAbri, "MERCADO ABRIL", -3000, ""),
		nova(10, ldAbri, `Estorno de "MERCADO ABRIL"`, 500, financas.NatEstorno),
		nova(11, ldAbri, "Pagamento recebido", 1000, financas.NatPagamento),
	}); err != nil {
		t.Fatal(err)
	}

	laExis, err := loFami.Listar(ctx, financas.Filtro{De: ldAbri, Ate: ldAbri.AddDate(0, 1, -1), SemLimite: true})
	if err != nil {
		t.Fatal(err)
	}
	laArqu := []financas.Transacao{
		nova(8, ldAbri, "LOJA X - Parcela 2/3", -5000, ""),
		nova(9, ldAbri, "MERCADO ABRIL", -3000, ""),
		nova(10, ldAbri, `Estorno de "MERCADO ABRIL"`, 500, financas.NatEstorno),
		nova(11, ldAbri, "Pagamento recebido", 1000, financas.NatPagamento),
	}
	loConc := financas.ConciliarFatura(laArqu, laExis, lcCart)
	if len(loConc.Sobram) != 1 || len(loConc.Novas) != 0 || len(loConc.Iguais) != 4 {
		t.Fatalf("conciliacao: %d saem, %d novas, %d iguais", len(loConc.Sobram), len(loConc.Novas), len(loConc.Iguais))
	}
	if _, err := loFami.AplicarConciliacao(ctx, loConc); err != nil {
		t.Fatal(err)
	}

	loResu, err := loFami.Resumo(ctx, ldAbri, ldAbri.AddDate(0, 1, -1))
	if err != nil {
		t.Fatal(err)
	}
	// gasto: 50 + 30 - 5 de estorno; o pagamento nao e entrada
	if loResu.Saidas != 7500 || loResu.Entradas != 0 {
		t.Errorf("abril: saidas %d, entradas %d; esperado 7500 e 0", loResu.Saidas, loResu.Entradas)
	}

	// abril aberta: 10 que sobraram de marco + 80 de compra - 5 de estorno - 10 pago = 75
	laFatu, err := loFami.Faturas(ctx, ldAbri, time.Date(1999, 3, 20, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	for _, loFatu := range laFatu {
		if loFatu.Conta != lcCart {
			continue
		}
		if loFatu.SaldoAnterior != 1000 || loFatu.Valor() != 7500 || loFatu.Futura {
			t.Errorf("fatura de abril = %+v (valor %d); esperado saldo 1000 e valor 7500", loFatu, loFatu.Valor())
		}
		return
	}
	t.Errorf("fatura do cartao de teste nao apareceu: %+v", laFatu)
}
