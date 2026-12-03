package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/armazenamento"
)

func TestFaturasDTOTrazOPeriodoDeOitoASete(t *testing.T) {
	ldDez := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	laFatu := []armazenamento.Fatura{{
		Conta: "Nubank Cartão", SaldoAnterior: 114410, SaldoInicial: 5,
		Compras: 488243, Estornos: 1990, Pagamentos: 223050,
	}}

	laJSON, err := json.Marshal(faturasDTO(ldDez, time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local), laFatu))
	if err != nil {
		t.Fatal(err)
	}
	lcJSON := string(laJSON)
	// a fatura de dezembro e o que foi comprado de 08/11 a 07/12; fecha dia 8 e vence dia 15
	for _, lcTrec := range []string{
		`"periodo_de":"2026-11-08"`, `"periodo_ate":"2026-12-07"`, `"fecha_em":"2026-12-08"`, `"vence_em":"2026-12-15"`,
		`"fatura_aberta":"2026-12"`, `"situacao":"aberta"`, `"valor_centavos":377613`, `"saldo_inicial_centavos":5`,
	} {
		if !strings.Contains(lcJSON, lcTrec) {
			t.Errorf("resposta sem %s:\n%s", lcTrec, lcJSON)
		}
	}

	// no dia 8 a fatura de dezembro fecha e a aberta passa a ser a de janeiro
	laJSON, _ = json.Marshal(faturasDTO(ldDez, time.Date(2026, 12, 8, 0, 0, 0, 0, time.Local), laFatu))
	lcJSON = string(laJSON)
	if !strings.Contains(lcJSON, `"situacao":"fechada"`) || !strings.Contains(lcJSON, `"fatura_aberta":"2027-01"`) {
		t.Errorf("no dia 8: %s", lcJSON)
	}
}

func TestFaturasDTOSemCartaoDevolveListaVazia(t *testing.T) {
	laJSON, _ := json.Marshal(faturasDTO(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local), time.Now(), nil))
	if !strings.Contains(string(laJSON), `"cartoes":[]`) {
		t.Errorf("sem cartao a lista tem que ser [], veio %s", laJSON)
	}
}
