package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/armazenamento"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// acima disto o valor digitado e erro de digitacao, nao fatura
const nMaxFatura = financas.Centavos(100_000_000) // R$ 1 milhao

// faturasDTO monta a resposta de /api/fatura. O periodo vai junto para a tela nao ter de saber
// em que dia o cartao fecha: a fatura de dezembro e o que foi comprado de 08/11 a 07/12.
func faturasDTO(pdMes, pdHoje time.Time, paFatu []armazenamento.Fatura) map[string]any {
	ldDe, ldAte := financas.PeriodoFatura(pdMes)
	ldAber := financas.FaturaAberta(pdHoje)

	laDTO := make([]map[string]any, 0, len(paFatu))
	for _, loFatu := range paFatu {
		lcSitu := "fechada"
		switch {
		case loFatu.Futura:
			lcSitu = "futura"
		case pdMes.Equal(ldAber):
			lcSitu = "aberta"
		}
		laDTO = append(laDTO, map[string]any{
			"conta":                   loFatu.Conta,
			"saldo_anterior_centavos": int64(loFatu.SaldoAnterior),
			"saldo_inicial_centavos":  int64(loFatu.SaldoInicial),
			"compras_centavos":        int64(loFatu.Compras),
			"estornos_centavos":       int64(loFatu.Estornos),
			"pagamentos_centavos":     int64(loFatu.Pagamentos),
			"valor_centavos":          int64(loFatu.Valor()),
			"desde":                   loFatu.Desde.Format("2006-01"),
			"situacao":                lcSitu,
		})
	}
	return map[string]any{
		"mes":           pdMes.Format("2006-01"),
		"periodo_de":    util.FormISO(ldDe),
		"periodo_ate":   util.FormISO(ldAte),
		"fecha_em":      util.FormISO(ldAte.AddDate(0, 0, 1)),
		"vence_em":      util.FormISO(util.InicMes(pdMes).AddDate(0, 0, financas.DiaVencimento-1)),
		"fatura_aberta": ldAber.Format("2006-01"),
		"cartoes":       laDTO,
	}
}

// acertarFatura recebe o valor que a pessoa esta vendo no app do banco e guarda a diferenca como
// saldo de antes da primeira fatura importada. E o que faz o site bater ate o centavo quando o
// cartao ja devia alguma coisa antes do primeiro arquivo.
func (s *Servidor) acertarFatura(w http.ResponseWriter, r *http.Request) {
	var loCorp struct {
		Conta         string `json:"conta"`
		Mes           string `json:"mes"`
		ValorCentavos *int64 `json:"valor_centavos"`
	}
	if err := json.NewDecoder(r.Body).Decode(&loCorp); err != nil {
		erroJSON(w, http.StatusBadRequest, "json invalido")
		return
	}
	ldMes, err := time.ParseInLocation("2006-01", strings.TrimSpace(loCorp.Mes), time.Local)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "mes fora do formato AAAA-MM")
		return
	}
	if loCorp.ValorCentavos == nil {
		erroJSON(w, http.StatusBadRequest, "informe valor_centavos: o valor da fatura que aparece no app")
		return
	}
	lnApp := financas.Centavos(*loCorp.ValorCentavos)
	if lnApp > nMaxFatura || lnApp < -nMaxFatura {
		erroJSON(w, http.StatusBadRequest, "valor fora do razoável para uma fatura")
		return
	}

	loDado := s.dadosFatura(r)
	ldHoje := time.Now()
	laFatu, err := loDado.Faturas(r.Context(), ldMes, ldHoje)
	if err != nil {
		erroInterno(w, err)
		return
	}
	for _, loFatu := range laFatu {
		if loFatu.Conta != loCorp.Conta {
			continue
		}
		// a fatura futura nao carrega saldo: acertar por ela mudaria as outras sem mudar a propria
		if loFatu.Futura {
			erroJSON(w, http.StatusBadRequest, "essa fatura ainda não abriu; acerte pela fatura aberta ou por uma fechada")
			return
		}
		lnNovo := financas.AjusteParaValor(lnApp, loFatu.Valor(), loFatu.SaldoInicial)
		if err := loDado.SalvarSaldoInicial(r.Context(), loFatu.Conta, lnNovo); err != nil {
			erroInterno(w, err)
			return
		}
		laFatu, err = loDado.Faturas(r.Context(), ldMes, ldHoje)
		if err != nil {
			erroInterno(w, err)
			return
		}
		responderJSON(w, http.StatusOK, faturasDTO(ldMes, ldHoje, laFatu))
		return
	}
	erroJSON(w, http.StatusNotFound, "não há fatura desse cartão nesse mês")
}
