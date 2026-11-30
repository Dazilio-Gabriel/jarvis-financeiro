package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// a projecao vai ate a ultima parcela, entre estes limites de meses
const (
	nProjecaoMin = 6
	nProjecaoMax = 24
)

// mesDaURL le ?mes=AAAA-MM; sem ele, o mes corrente
func mesDaURL(r *http.Request) (time.Time, error) {
	lcMes := r.URL.Query().Get("mes")
	if lcMes == "" {
		return util.InicMes(time.Now()), nil
	}
	return time.ParseInLocation("2006-01", lcMes, time.Local)
}

// nomeCorDe devolve o nome e a cor de uma categoria pelo id (nil = sem categoria)
func nomeCorDe(paCate []financas.Categoria) func(*int64) (string, string) {
	loCate := map[int64]financas.Categoria{}
	for _, loItem := range paCate {
		loCate[loItem.ID] = loItem
	}
	return func(poID *int64) (string, string) {
		if poID == nil {
			return "Sem categoria", financas.CorSemCategoria
		}
		loItem := loCate[*poID]
		return loItem.Nome, loItem.Cor
	}
}

// todas as compras parceladas da familia, de todas as faturas importadas. A parcela e sempre
// contada pelo mes da fatura: e nele que ela pesa, qualquer que seja a visao escolhida na tela.
func (s *Servidor) comprasParceladas(r *http.Request) ([]financas.CompraParcelada, error) {
	laTran, err := s.dados(r).Listar(r.Context(),
		financas.Filtro{Tipo: financas.Debito, Parceladas: true, SemLimite: true})
	if err != nil {
		return nil, err
	}
	// os estornos dizem quais compras foram canceladas (e param de ser projetadas)
	laCred, err := s.dados(r).Listar(r.Context(), financas.Filtro{Tipo: financas.Credito, SemLimite: true})
	if err != nil {
		return nil, err
	}
	for _, loCred := range laCred {
		if loCred.Natureza == financas.NatEstorno {
			laTran = append(laTran, loCred)
		}
	}
	return financas.ComprasParceladas(laTran), nil
}

// compraDaURL acha a compra pelo {id} da rota (o menor id entre as parcelas dela)
func (s *Servidor) compraDaURL(w http.ResponseWriter, r *http.Request) (financas.CompraParcelada, bool) {
	lnID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "id invalido")
		return financas.CompraParcelada{}, false
	}
	laComp, err := s.comprasParceladas(r)
	if err != nil {
		erroInterno(w, err)
		return financas.CompraParcelada{}, false
	}
	for _, loComp := range laComp {
		if loComp.ID == lnID {
			return loComp, true
		}
	}
	erroJSON(w, http.StatusNotFound, "compra parcelada nao encontrada")
	return financas.CompraParcelada{}, false
}

// listarParceladas: as compras, o que pesa na fatura do mes, o que ainda falta e a projecao
func (s *Servidor) listarParceladas(w http.ResponseWriter, r *http.Request) {
	ldMes, err := mesDaURL(r)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "mes fora do formato AAAA-MM")
		return
	}
	laComp, err := s.comprasParceladas(r)
	if err != nil {
		erroInterno(w, err)
		return
	}
	laCate, err := s.dados(r).ListarCategorias(r.Context())
	if err != nil {
		erroInterno(w, err)
		return
	}
	nomeCor := nomeCorDe(laCate)

	var lnNoMe, lnFalt int64
	lnAtiv, lnRepe := 0, 0
	ldUlti := ldMes
	laDTO := make([]map[string]any, 0, len(laComp))
	for _, loComp := range laComp {
		lnNume := loComp.NumeroEm(ldMes)
		lcSitu := "ativa"
		switch {
		case loComp.CanceladaEm(ldMes):
			lcSitu = "cancelada"
		case lnNume < 1:
			lcSitu = "futura"
		case lnNume > loComp.Total:
			lcSitu = "quitada"
		}
		if lcSitu == "ativa" {
			lnAtiv++
		}
		if loComp.Copias > 1 && (lcSitu == "ativa" || lcSitu == "futura") {
			lnRepe++
		}
		if loComp.Termina().After(ldUlti) {
			ldUlti = loComp.Termina()
		}
		lnNoMe += int64(loComp.NoMes(ldMes))
		lnFalt += int64(loComp.Restante(ldMes))

		laParc := make([]map[string]any, 0, len(loComp.Parcelas))
		for _, loParc := range loComp.Parcelas {
			laParc = append(laParc, map[string]any{
				"id":             loParc.ID,
				"numero":         loParc.Numero,
				"mes":            loParc.Mes.Format("2006-01"),
				"data":           util.FormISO(loParc.Data),
				"valor_centavos": int64(loParc.Valor),
				"descricao":      loParc.Descricao,
			})
		}
		lcNome, lcCor := nomeCor(loComp.CategoriaID)
		laDTO = append(laDTO, map[string]any{
			"id":                   loComp.ID,
			"estabelecimento":      loComp.Estabelecimento,
			"descricao":            loComp.Descricao,
			"categoria_id":         loComp.CategoriaID,
			"categoria":            lcNome,
			"cor":                  lcCor,
			"total":                loComp.Total,
			"valor_centavos":       int64(loComp.Valor),
			"copias":               loComp.Copias,
			"inicio":               loComp.Inicio.Format("2006-01"),
			"termina":              loComp.Termina().Format("2006-01"),
			"numero":               lnNume,
			"pagas":                loComp.Pagas(ldMes),
			"no_mes_centavos":      int64(loComp.NoMes(ldMes)),
			"restante_centavos":    int64(loComp.Restante(ldMes)),
			"valor_total_centavos": int64(loComp.ValorTotal()),
			"situacao":             lcSitu,
			"cancelada":            mesOuVazio(loComp.Cancelada),
			"parcelas":             laParc,
		})
	}

	// quanto as parcelas tiram de cada fatura daqui para frente, por categoria (grafico empilhado)
	lnMese := (ldUlti.Year()-ldMes.Year())*12 + int(ldUlti.Month()) - int(ldMes.Month()) + 1
	lnMese = min(max(lnMese, nProjecaoMin), nProjecaoMax)
	laProj := make([]map[string]any, 0, lnMese)
	for lnIdx := 0; lnIdx < lnMese; lnIdx++ {
		ldIni := ldMes.AddDate(0, lnIdx, 0)
		loPorC := map[string]int64{}
		loCorC := map[string]string{}
		laOrde := []string{}
		var lnTota int64
		for _, loComp := range laComp {
			lnValo := int64(loComp.NoMes(ldIni))
			if lnValo == 0 {
				continue
			}
			lcNome, lcCor := nomeCor(loComp.CategoriaID)
			if _, llExis := loPorC[lcNome]; !llExis {
				laOrde = append(laOrde, lcNome)
				loCorC[lcNome] = lcCor
			}
			loPorC[lcNome] += lnValo
			lnTota += lnValo
		}
		laPart := make([]map[string]any, 0, len(laOrde))
		for _, lcNome := range laOrde {
			laPart = append(laPart, map[string]any{"nome": lcNome, "cor": loCorC[lcNome], "total_centavos": loPorC[lcNome]})
		}
		laProj = append(laProj, map[string]any{
			"mes": ldIni.Format("2006-01"), "total_centavos": lnTota, "categorias": laPart,
		})
	}

	responderJSON(w, http.StatusOK, map[string]any{
		"mes":               ldMes.Format("2006-01"),
		"compras":           laDTO,
		"no_mes_centavos":   lnNoMe,
		"restante_centavos": lnFalt,
		"ativas":            lnAtiv,
		"repetidas":         lnRepe,
		"projecao":          laProj,
	})
}

// categorizarParcelada muda a categoria de todas as parcelas da compra. As que ainda vao chegar
// herdam na importacao (financas.HerdarCategoria). Nao cria regra: a proxima compra no mesmo lugar
// pode ser outra coisa (Mercado Livre).
func (s *Servidor) categorizarParcelada(w http.ResponseWriter, r *http.Request) {
	var loCorp struct {
		CategoriaID *int64 `json:"categoria_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&loCorp); err != nil {
		erroJSON(w, http.StatusBadRequest, "json invalido")
		return
	}
	loComp, llOk := s.compraDaURL(w, r)
	if !llOk {
		return
	}
	for _, lnTran := range loComp.IDs() {
		if err := s.dados(r).Categorizar(r.Context(), lnTran, loCorp.CategoriaID); err != nil {
			erroInterno(w, err)
			return
		}
	}
	responderJSON(w, http.StatusOK, map[string]int{"parcelas": len(loComp.Parcelas)})
}

// apagarRepetidas tira as copias da compra: de cada parcela fica so a primeira gravada
func (s *Servidor) apagarRepetidas(w http.ResponseWriter, r *http.Request) {
	loComp, llOk := s.compraDaURL(w, r)
	if !llOk {
		return
	}
	laRepe := loComp.Repetidas()
	if len(laRepe) == 0 {
		erroJSON(w, http.StatusBadRequest, "essa compra nao tem parcela repetida")
		return
	}
	lnApag, err := s.dados(r).ApagarTransacoes(r.Context(), laRepe)
	if err != nil {
		erroInterno(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]int{"removidas": lnApag})
}

// fatura: a conta do app do banco para cada cartao no mes (saldo anterior + compras - estornos -
// pagamentos). O saldo anterior so existe a partir da primeira fatura importada.
func (s *Servidor) fatura(w http.ResponseWriter, r *http.Request) {
	ldMes, err := mesDaURL(r)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "mes fora do formato AAAA-MM")
		return
	}
	laFatu, err := s.dadosFatura(r).Faturas(r.Context(), ldMes, time.Now())
	if err != nil {
		erroInterno(w, err)
		return
	}
	laDTO := make([]map[string]any, 0, len(laFatu))
	for _, loFatu := range laFatu {
		lcSitu := "fechada"
		switch {
		case loFatu.Futura:
			lcSitu = "futura"
		case ldMes.Equal(financas.FaturaAberta(time.Now())):
			lcSitu = "aberta"
		}
		laDTO = append(laDTO, map[string]any{
			"conta":                   loFatu.Conta,
			"saldo_anterior_centavos": int64(loFatu.SaldoAnterior),
			"compras_centavos":        int64(loFatu.Compras),
			"estornos_centavos":       int64(loFatu.Estornos),
			"pagamentos_centavos":     int64(loFatu.Pagamentos),
			"valor_centavos":          int64(loFatu.Valor()),
			"desde":                   loFatu.Desde.Format("2006-01"),
			"situacao":                lcSitu,
		})
	}
	responderJSON(w, http.StatusOK, map[string]any{"mes": ldMes.Format("2006-01"), "cartoes": laDTO})
}

func mesOuVazio(pdMes time.Time) string {
	if pdMes.IsZero() {
		return ""
	}
	return pdMes.Format("2006-01")
}
