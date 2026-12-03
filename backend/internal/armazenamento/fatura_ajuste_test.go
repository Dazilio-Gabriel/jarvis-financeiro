package armazenamento

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
)

// o saldo inicial e o que faz a fatura do site bater com o app ate o centavo
func TestIntegracaoSaldoInicialDaFatura(t *testing.T) {
	loRepo := abrirTeste(t)
	ctx := context.Background()
	loUsua, err := loRepo.Cadastrar(ctx, "Ajuste", fmt.Sprintf("ajuste-%d@jarvis.local", time.Now().UnixNano()), "h", "", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { loRepo.ApagarConta(context.Background(), loUsua.ID) })
	loFami := loRepo.Familia(loUsua.FamiliaID)

	ldNov := time.Date(1997, 11, 1, 0, 0, 0, 0, time.Local)
	ldDez := ldNov.AddDate(0, 1, 0)
	ldJan := ldNov.AddDate(0, 2, 0)
	nova := func(pdMes time.Time, pnDia int, pcDesc string, pnValo financas.Centavos, pcNatu string) financas.Transacao {
		loTipo := financas.Debito
		if pnValo > 0 {
			loTipo = financas.Credito
		}
		return financas.Transacao{Data: pdMes.AddDate(0, 0, pnDia), MesRef: pdMes, Descricao: pcDesc, Valor: pnValo,
			Tipo: loTipo, Natureza: pcNatu, Conta: "Teste Cartão", Fonte: "teste"}
	}
	laTran := []financas.Transacao{
		nova(ldNov, 2, "COMPRA DE NOVEMBRO", -100000, financas.NatNormal),
		nova(ldDez, 1, "Pagamento recebido", 90000, financas.NatPagamento), // pagou novembro quase todo
		nova(ldDez, 3, "COMPRA DE DEZEMBRO", -50000, financas.NatNormal),
		nova(ldJan, 3, "PARCELA FUTURA", -7000, financas.NatNormal),
	}
	if _, _, err := loFami.InserirLote(ctx, laTran); err != nil {
		t.Fatal(err)
	}

	// "hoje" no meio do periodo de dezembro: dezembro e a fatura aberta, janeiro ainda nao abriu
	ldHoje := time.Date(1997, 11, 20, 0, 0, 0, 0, time.Local)
	valor := func(pdMes time.Time) Fatura {
		t.Helper()
		laFatu, err := loFami.Faturas(ctx, pdMes, ldHoje)
		if err != nil || len(laFatu) != 1 {
			t.Fatalf("faturas de %s: %v (%d)", pdMes.Format("2006-01"), err, len(laFatu))
		}
		return laFatu[0]
	}

	if lnValo := valor(ldDez).Valor(); lnValo != 60000 { // 100.000 - 90.000 + 50.000
		t.Fatalf("dezembro sem ajuste = %d", lnValo)
	}

	// o app mostra R$ 600,05: havia 5 centavos de antes do primeiro arquivo
	loDez := valor(ldDez)
	if err := loFami.SalvarSaldoInicial(ctx, loDez.Conta, financas.AjusteParaValor(60005, loDez.Valor(), loDez.SaldoInicial)); err != nil {
		t.Fatal(err)
	}
	if loDez = valor(ldDez); loDez.Valor() != 60005 || loDez.SaldoInicial != 5 {
		t.Errorf("dezembro com ajuste = %d (saldo inicial %d)", loDez.Valor(), loDez.SaldoInicial)
	}
	// o saldo vem de antes de tudo: novembro tambem ganha os 5 centavos
	if lnValo := valor(ldNov).Valor(); lnValo != 100005 {
		t.Errorf("novembro com ajuste = %d", lnValo)
	}
	// fatura que ainda nao abriu nao carrega saldo nenhum, nem o inicial
	if loJan := valor(ldJan); !loJan.Futura || loJan.Valor() != 7000 {
		t.Errorf("janeiro (futura) = %+v", loJan)
	}

	// acertar de novo, agora pelo nome antigo do mesmo cartao, troca o ajuste em vez de somar
	if err := loFami.SalvarSaldoInicial(ctx, "Teste", 7); err != nil {
		t.Fatal(err)
	}
	if loDez = valor(ldDez); loDez.SaldoInicial != 7 || loDez.Valor() != 60007 {
		t.Errorf("depois de acertar de novo: valor %d, saldo inicial %d (somou os dois ajustes?)", loDez.Valor(), loDez.SaldoInicial)
	}
}
