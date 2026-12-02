package web

import (
	"net/http"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

type alertaDTO struct {
	Tipo               string `json:"tipo"`
	Gravidade          string `json:"gravidade"`
	CategoriaID        *int64 `json:"categoria_id"`
	Categoria          string `json:"categoria"`
	Titulo             string `json:"titulo"`
	Texto              string `json:"texto"`
	ValorCentavos      int64  `json:"valor_centavos"`
	ReferenciaCentavos int64  `json:"referencia_centavos"`
	Descricao          string `json:"descricao,omitempty"`
	Data               string `json:"data,omitempty"`
}

// alertas devolve os avisos do mes (orcamento estourado ou perto do limite, gasto fora do
// padrao). Segue a visao escolhida na tela, como o resumo: os numeros dos dois tem que bater.
func (s *Servidor) alertas(w http.ResponseWriter, r *http.Request) {
	ldMes, err := mesDaURL(r)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "mes fora do formato AAAA-MM")
		return
	}
	laAler, err := financas.AlertasDoMes(r.Context(), s.dados(r), ldMes)
	if err != nil {
		erroInterno(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"mes":     ldMes.Format("2006-01"),
		"alertas": paraAlertasDTO(laAler),
	})
}

func paraAlertasDTO(paAler []financas.Alerta) []alertaDTO {
	laDTO := make([]alertaDTO, 0, len(paAler)) // nunca null: a tela faz .length direto
	for _, loAler := range paAler {
		laDTO = append(laDTO, alertaDTO{
			Tipo: loAler.Tipo, Gravidade: loAler.Gravidade,
			CategoriaID: loAler.CategoriaID, Categoria: loAler.Categoria,
			Titulo: loAler.Titulo, Texto: loAler.Texto,
			ValorCentavos: int64(loAler.Valor), ReferenciaCentavos: int64(loAler.Referencia),
			Descricao: loAler.Descricao, Data: util.FormISO(loAler.Data),
		})
	}
	return laDTO
}
