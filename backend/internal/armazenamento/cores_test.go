package armazenamento

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
)

func TestIntegracaoReorganizarCoresPeloGasto(t *testing.T) {
	loRepo := abrirTeste(t)
	ctx := context.Background()
	loUsua, err := loRepo.Cadastrar(ctx, "Cores", fmt.Sprintf("cores-%d@jarvis.local", time.Now().UnixNano()), "h", "", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { loRepo.ApagarConta(context.Background(), loUsua.ID) })
	loFami := loRepo.Familia(loUsua.FamiliaID)

	laCate, err := loFami.ListarCategorias(ctx)
	if err != nil {
		t.Fatal(err)
	}
	loID := map[string]int64{}
	for _, loCate := range laCate {
		loID[loCate.Nome] = loCate.ID
	}

	// Lazer e quem mais gasta, depois Saude; o estorno abate e o pagamento de fatura nao conta
	ldDia := time.Date(1996, 4, 10, 0, 0, 0, 0, time.Local)
	compra := func(pcCate, pcDesc string, pnValo financas.Centavos, pcNatu string) financas.Transacao {
		lnCate := loID[pcCate]
		loTipo := financas.Debito
		if pnValo > 0 {
			loTipo = financas.Credito
		}
		return financas.Transacao{Data: ldDia, Descricao: pcDesc, Valor: pnValo, Tipo: loTipo, Natureza: pcNatu,
			CategoriaID: &lnCate, Fonte: "teste"}
	}
	if _, _, err := loFami.InserirLote(ctx, []financas.Transacao{
		compra("Lazer", "SHOW", -90000, financas.NatNormal),
		compra("Saúde", "FARMACIA", -50000, financas.NatNormal),
		compra("Saúde", "CONSULTA", -20000, financas.NatNormal),
		compra("Saúde", "Estorno de CONSULTA", 20000, financas.NatEstorno),
		compra("Mercado", "Pagamento de fatura", -999999, financas.NatPagamento),
		compra("Outros", "DIVERSOS", -999999, financas.NatNormal),
	}); err != nil {
		t.Fatal(err)
	}

	loGast, err := loFami.GastoTotalPorCategoria(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if loGast[loID["Saúde"]] != 50000 || loGast[loID["Mercado"]] != 0 {
		t.Errorf("gasto: Saude %d (esperado 50000, estorno abate), Mercado %d (pagamento nao e gasto)",
			loGast[loID["Saúde"]], loGast[loID["Mercado"]])
	}

	lnMuda, err := loFami.ReorganizarCores(ctx)
	if err != nil || lnMuda == 0 {
		t.Fatalf("reorganizar: %d mudaram, %v", lnMuda, err)
	}
	laCate, _ = loFami.ListarCategorias(ctx)
	loCor := map[string]string{}
	for _, loCate := range laCate {
		loCor[loCate.Nome] = loCate.Cor
	}
	if loCor["Lazer"] != financas.PaletaCategorias[0] || loCor["Saúde"] != financas.PaletaCategorias[1] {
		t.Errorf("Lazer %s e Saude %s; esperado as duas primeiras cores da paleta", loCor["Lazer"], loCor["Saúde"])
	}
	if loCor["Outros"] != financas.CorNeutra {
		t.Errorf("Outros saiu do cinza: %s", loCor["Outros"])
	}

	// rodar de novo nao muda nada
	if lnMuda, err := loFami.ReorganizarCores(ctx); err != nil || lnMuda != 0 {
		t.Errorf("segunda vez mudou %d (%v)", lnMuda, err)
	}
}
