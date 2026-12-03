package financas

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// Tipos de alerta. Regra fixa e explicavel de proposito: aviso sobre dinheiro tem que poder ser
// conferido na mao, e por isso nao passa pelo LLM.
const (
	AlertaEstourou      = "orcamento_estourado"
	AlertaPerto         = "orcamento_perto"
	AlertaCategoriaAlta = "categoria_acima_do_normal"
	AlertaCompraAtipica = "compra_atipica"

	GravidadeAlta  = "alta"
	GravidadeMedia = "media"
)

const (
	nPertoPct       = 80              // % da meta a partir do qual avisa antes de estourar
	nAltaPct        = 150             // categoria: % da media dos meses anteriores
	nAltaMinimo     = Centavos(10000) // e pelo menos R$ 100 acima dela, para nao avisar de troco
	nAltaMeses      = 2               // meses de historico para existir um "normal"
	nAtipicaVezes   = 3               // compra: vezes a mediana da categoria
	nAtipicaMinimo  = Centavos(15000) // compra pequena nunca e atipica
	nAtipicaAmostra = 5               // compras no historico da categoria para existir um "normal"
	nRecorrentePct  = 70              // mesma loja ja cobrou pelo menos isso do valor: e conta fixa
	nMaxAtipicas    = 3
	nMaxAlertas     = 8

	// MesesHistorico e quanto para tras o "normal" olha
	MesesHistorico = 3
)

// Alerta e um aviso do mes. Valor e o gasto que disparou; Referencia, aquilo com que foi
// comparado (a meta, a media dos meses anteriores ou a mediana da categoria).
type Alerta struct {
	Tipo        string
	Gravidade   string
	CategoriaID *int64
	Categoria   string
	Titulo      string
	Texto       string
	Valor       Centavos
	Referencia  Centavos
	Descricao   string    // so na compra atipica
	Data        time.Time // so na compra atipica
}

// Alertas monta os avisos do mes: poAtua e o resumo do mes, paAnte os resumos dos meses
// anteriores (qualquer ordem), paTran os lancamentos do mes e paHist os dos meses anteriores.
func Alertas(poAtua Resumo, paAnte []Resumo, paTran, paHist []Transacao) []Alerta {
	laAler := alertasOrcamento(poAtua)
	laAler = append(laAler, alertasCategoriaAlta(poAtua, paAnte)...)
	laAler = append(laAler, alertasCompraAtipica(nomesCategoria(poAtua, paAnte), paTran, paHist)...)

	// o mais grave em cima; entre iguais, o que mais passou da referencia
	sort.SliceStable(laAler, func(i, j int) bool {
		if laAler[i].Gravidade != laAler[j].Gravidade {
			return laAler[i].Gravidade == GravidadeAlta
		}
		return laAler[i].Valor-laAler[i].Referencia > laAler[j].Valor-laAler[j].Referencia
	})
	if len(laAler) > nMaxAlertas {
		laAler = laAler[:nMaxAlertas]
	}
	return laAler
}

func alertasOrcamento(poAtua Resumo) []Alerta {
	laAler := []Alerta{}
	for _, loCate := range poAtua.PorCategoria {
		if loCate.Orcamento == nil || *loCate.Orcamento <= 0 {
			continue
		}
		lnMeta := *loCate.Orcamento
		lnPct := int64(loCate.Total) * 100 / int64(lnMeta)

		switch {
		case loCate.Total > lnMeta:
			laAler = append(laAler, Alerta{
				Tipo: AlertaEstourou, Gravidade: GravidadeAlta,
				CategoriaID: loCate.CategoriaID, Categoria: loCate.Nome,
				Titulo: loCate.Nome + " estourou o orçamento",
				Texto: fmt.Sprintf("%s de %s (%d%% da meta): %s acima.",
					loCate.Total, lnMeta, lnPct, loCate.Total-lnMeta),
				Valor: loCate.Total, Referencia: lnMeta,
			})
		case lnPct >= nPertoPct:
			laAler = append(laAler, Alerta{
				Tipo: AlertaPerto, Gravidade: GravidadeMedia,
				CategoriaID: loCate.CategoriaID, Categoria: loCate.Nome,
				Titulo: loCate.Nome + " está perto do limite",
				Texto: fmt.Sprintf("%s de %s (%d%% da meta): sobram %s.",
					loCate.Total, lnMeta, lnPct, lnMeta-loCate.Total),
				Valor: loCate.Total, Referencia: lnMeta,
			})
		}
	}
	return laAler
}

// alertasCategoriaAlta compara o mes com a media dos anteriores que tiveram algum gasto. Mes em
// andamento contra mes fechado erra para o lado seguro: avisa menos, nunca a mais.
func alertasCategoriaAlta(poAtua Resumo, paAnte []Resumo) []Alerta {
	lnMese := 0
	loSoma := map[int64]Centavos{}
	for _, loAnte := range paAnte {
		if loAnte.Saidas <= 0 {
			continue // mes sem dado nao e "gastou zero": a familia ainda nao usava o sistema
		}
		lnMese++
		for _, loCate := range loAnte.PorCategoria {
			if loCate.CategoriaID != nil {
				loSoma[*loCate.CategoriaID] += loCate.Total
			}
		}
	}
	if lnMese < nAltaMeses {
		return nil
	}

	laAler := []Alerta{}
	for _, loCate := range poAtua.PorCategoria {
		if loCate.CategoriaID == nil {
			continue // "sem categoria" muda a cada importacao: nao tem padrao para comparar
		}
		lnMedi := loSoma[*loCate.CategoriaID] / Centavos(lnMese)
		if lnMedi <= 0 || loCate.Total-lnMedi < nAltaMinimo || int64(loCate.Total)*100 < int64(lnMedi)*nAltaPct {
			continue
		}
		laAler = append(laAler, Alerta{
			Tipo: AlertaCategoriaAlta, Gravidade: GravidadeMedia,
			CategoriaID: loCate.CategoriaID, Categoria: loCate.Nome,
			Titulo: loCate.Nome + " acima do normal",
			Texto: fmt.Sprintf("%s neste mês, contra a média de %s nos últimos %d meses (%d%% a mais).",
				loCate.Total, lnMedi, lnMese, int64(loCate.Total-lnMedi)*100/int64(lnMedi)),
			Valor: loCate.Total, Referencia: lnMedi,
		})
	}
	return laAler
}

// alertasCompraAtipica acha a compra muito maior que o costume da categoria. Conta fixa (o
// aluguel dentro de Moradia) nao entra: a mesma loja ja cobrou valor parecido antes.
func alertasCompraAtipica(poNome map[int64]string, paTran, paHist []Transacao) []Alerta {
	// compra devolvida no mesmo mes nao e gasto: o estorno diz de qual loja e de quanto foi
	loEsto := map[string][]Centavos{}
	for _, loTran := range paTran {
		if loTran.Natureza == NatEstorno {
			lcLoja := LojaDoEstorno(loTran.Descricao)
			loEsto[lcLoja] = append(loEsto[lcLoja], abs(loTran.Valor))
		}
	}

	loValo := map[int64][]Centavos{} // compras do historico por categoria (0 = sem categoria)
	loLoja := map[string]Centavos{}  // maior compra que cada loja ja teve
	for _, loTran := range paHist {
		if !compraComum(loTran) {
			continue
		}
		lnValo := -loTran.Valor
		loValo[chaveCategoria(loTran.CategoriaID)] = append(loValo[chaveCategoria(loTran.CategoriaID)], lnValo)
		if lcLoja := NomeEstabelecimento(loTran.Descricao); lnValo > loLoja[lcLoja] {
			loLoja[lcLoja] = lnValo
		}
	}

	laAler := []Alerta{}
	for _, loTran := range paTran {
		if !compraComum(loTran) {
			continue
		}
		lnValo := -loTran.Valor
		laHist := loValo[chaveCategoria(loTran.CategoriaID)]
		if lnValo < nAtipicaMinimo || len(laHist) < nAtipicaAmostra {
			continue
		}
		// parcela 2 em diante e a mesma compra de novo: o aviso ja saiu na primeira
		if lnAtua, _, llParc := Parcela(loTran.Descricao); llParc && lnAtua > 1 {
			continue
		}
		lnMedi := mediana(laHist)
		if lnMedi <= 0 || lnValo < lnMedi*nAtipicaVezes {
			continue
		}
		lcLoja := NomeEstabelecimento(loTran.Descricao)
		if int64(loLoja[lcLoja])*100 >= int64(lnValo)*nRecorrentePct {
			continue
		}
		if lnPos := slices.Index(loEsto[lcLoja], lnValo); lnPos >= 0 {
			loEsto[lcLoja] = slices.Delete(loEsto[lcLoja], lnPos, lnPos+1) // um estorno cancela uma compra so
			continue
		}

		lcCate := "Sem categoria"
		if loTran.CategoriaID != nil {
			// categoria apagada ou sem nome conhecido: melhor um nome neutro que um titulo cortado
			if lcCate = poNome[*loTran.CategoriaID]; lcCate == "" {
				lcCate = "Outra categoria"
			}
		}
		laAler = append(laAler, Alerta{
			Tipo: AlertaCompraAtipica, Gravidade: GravidadeMedia,
			CategoriaID: loTran.CategoriaID, Categoria: lcCate,
			Titulo: "Compra fora do padrão em " + lcCate,
			Texto: fmt.Sprintf("%s em %s, no dia %s: %d vezes a compra típica da categoria (%s).",
				lnValo, NomeEstabelecimento(loTran.Descricao), util.FormData(loTran.Data), int64(lnValo/lnMedi), lnMedi),
			Valor: lnValo, Referencia: lnMedi,
			Descricao: loTran.Descricao, Data: loTran.Data,
		})
	}

	sort.SliceStable(laAler, func(i, j int) bool { return laAler[i].Valor > laAler[j].Valor })
	if len(laAler) > nMaxAtipicas {
		laAler = laAler[:nMaxAtipicas]
	}
	return laAler
}

// nomesCategoria junta os nomes do mes e dos anteriores: o resumo so lista categoria com gasto
// liquido positivo, e a compra estornada em parte pode ter zerado a dela neste mes
func nomesCategoria(poAtua Resumo, paAnte []Resumo) map[int64]string {
	loNome := map[int64]string{}
	for _, loResu := range append([]Resumo{poAtua}, paAnte...) {
		for _, loCate := range loResu.PorCategoria {
			if loCate.CategoriaID != nil && loNome[*loCate.CategoriaID] == "" {
				loNome[*loCate.CategoriaID] = loCate.Nome
			}
		}
	}
	return loNome
}

func abs(pnValo Centavos) Centavos {
	if pnValo < 0 {
		return -pnValo
	}
	return pnValo
}

// compraComum: saida de verdade (pagamento de fatura e estorno nao sao compra)
func compraComum(poTran Transacao) bool {
	return poTran.Tipo == Debito && poTran.Natureza == NatNormal && poTran.Valor < 0
}

func chaveCategoria(poCate *int64) int64 {
	if poCate == nil {
		return 0
	}
	return *poCate
}

func mediana(paValo []Centavos) Centavos {
	laOrde := slices.Sorted(slices.Values(paValo)) // copia: ordenar nao pode mexer no slice de quem chamou
	lnMeio := len(laOrde) / 2
	if len(laOrde)%2 == 1 {
		return laOrde[lnMeio]
	}
	return (laOrde[lnMeio-1] + laOrde[lnMeio]) / 2
}

// FonteAlertas e o que os alertas leem do repositorio (a Familia do armazenamento ja atende)
type FonteAlertas interface {
	Resumo(ctx context.Context, pdDe, pdAte time.Time) (Resumo, error)
	Listar(ctx context.Context, poFilt Filtro) ([]Transacao, error)
}

// AlertasDoMes busca o mes e os MesesHistorico anteriores e monta os avisos. Um lugar so para a
// tela e para o assistente: os dois sempre mostram a mesma lista.
func AlertasDoMes(ctx context.Context, poFont FonteAlertas, pdMes time.Time) ([]Alerta, error) {
	ldMes := util.InicMes(pdMes)
	ldFim := ldMes.AddDate(0, 1, -1)

	loAtua, err := poFont.Resumo(ctx, ldMes, ldFim)
	if err != nil {
		return nil, err
	}
	laAnte := make([]Resumo, 0, MesesHistorico)
	for lnVolt := 1; lnVolt <= MesesHistorico; lnVolt++ {
		ldIni := ldMes.AddDate(0, -lnVolt, 0)
		loAnte, err := poFont.Resumo(ctx, ldIni, ldIni.AddDate(0, 1, -1))
		if err != nil {
			return nil, err
		}
		laAnte = append(laAnte, loAnte)
	}

	laTran, err := poFont.Listar(ctx, Filtro{De: ldMes, Ate: ldFim, SemLimite: true})
	if err != nil {
		return nil, err
	}
	laHist, err := poFont.Listar(ctx, Filtro{De: ldMes.AddDate(0, -MesesHistorico, 0), Ate: ldMes.AddDate(0, 0, -1), SemLimite: true})
	if err != nil {
		return nil, err
	}
	return Alertas(loAtua, laAnte, laTran, laHist), nil
}
