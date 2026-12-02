package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
)

func TestAlertasDTO(t *testing.T) {
	lnCate := int64(4)
	laDTO := paraAlertasDTO([]financas.Alerta{
		{Tipo: financas.AlertaEstourou, Gravidade: financas.GravidadeAlta, CategoriaID: &lnCate, Categoria: "Mercado",
			Titulo: "Mercado estourou o orçamento", Texto: "R$ 1.523,10 de R$ 1.400,00", Valor: 152310, Referencia: 140000},
		{Tipo: financas.AlertaCompraAtipica, Gravidade: financas.GravidadeMedia, Categoria: "Sem categoria",
			Valor: 289900, Referencia: 20000, Descricao: "MAGAZINE ELETRO", Data: time.Date(2026, 10, 14, 0, 0, 0, 0, time.Local)},
	})

	laJSON, err := json.Marshal(laDTO)
	if err != nil {
		t.Fatal(err)
	}
	lcJSON := string(laJSON)
	// dinheiro sai em centavos inteiros, como no resto da API; a tela e quem formata
	for _, lcTrec := range []string{`"valor_centavos":152310`, `"referencia_centavos":140000`, `"categoria_id":4`,
		`"categoria_id":null`, `"data":"2026-10-14"`, `"descricao":"MAGAZINE ELETRO"`} {
		if !strings.Contains(lcJSON, lcTrec) {
			t.Errorf("json sem %s:\n%s", lcTrec, lcJSON)
		}
	}
	// alerta de orcamento nao tem compra: os dois campos somem em vez de irem vazios
	if strings.Count(lcJSON, `"data"`) != 1 || strings.Count(lcJSON, `"descricao"`) != 1 {
		t.Errorf("data/descricao deviam aparecer so na compra atipica:\n%s", lcJSON)
	}
}

func TestAlertasDTOVazioNaoENull(t *testing.T) {
	laJSON, _ := json.Marshal(paraAlertasDTO(nil))
	if string(laJSON) != "[]" {
		t.Errorf("sem alerta o JSON tem que ser [], veio %s", laJSON)
	}
}
