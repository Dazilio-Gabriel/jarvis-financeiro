package financas

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ParcelaCompra e uma parcela ja importada: uma linha de fatura
type ParcelaCompra struct {
	ID          int64
	Numero      int
	Mes         time.Time // mes da fatura em que a parcela caiu
	Data        time.Time
	Valor       Centavos // positivo
	Descricao   string
	CategoriaID *int64
}

// CompraParcelada junta as parcelas de uma mesma compra, de todas as faturas importadas.
// A parcela 3/12 de novembro e a 4/12 de dezembro sao a mesma compra, e nao dois gastos.
type CompraParcelada struct {
	ID              int64 // menor id entre as parcelas: identifica a compra para a tela
	Estabelecimento string
	Descricao       string // a da fatura, sem o "Parcela N/M"
	CategoriaID     *int64 // a da parcela mais recente
	Total           int    // numero de parcelas
	Valor           Centavos
	Copias          int       // >1: a mesma parcela aparece mais de uma vez na mesma fatura
	Inicio          time.Time // fatura da 1a parcela
	Cancelada       time.Time // fatura do estorno da compra inteira; zero = nao foi cancelada
	Parcelas        []ParcelaCompra
}

// CanceladaEm diz se, na fatura do mes, a compra ja tinha sido estornada
func (c CompraParcelada) CanceladaEm(pdMes time.Time) bool {
	return !c.Cancelada.IsZero() && !pdMes.Before(c.Cancelada)
}

// Termina e a fatura da ultima parcela
func (c CompraParcelada) Termina() time.Time {
	return c.Inicio.AddDate(0, c.Total-1, 0)
}

// NumeroEm diz qual parcela cai na fatura do mes: 0 ou menos = ainda nao comecou; acima do
// total = ja terminou. Vale tambem para mes sem fatura importada (projecao).
func (c CompraParcelada) NumeroEm(pdMes time.Time) int {
	return mesesEntre(c.Inicio, pdMes) + 1
}

// NoMes e quanto a compra pesa na fatura do mes: o valor das linhas que vieram na fatura; mes sem
// fatura importada, a projecao
func (c CompraParcelada) NoMes(pdMes time.Time) Centavos {
	var lnLinh Centavos
	llTem := false
	for _, loParc := range c.Parcelas {
		if loParc.Mes.Equal(pdMes) {
			lnLinh += loParc.Valor
			llTem = true
		}
	}
	if llTem {
		return lnLinh
	}
	lnNume := c.NumeroEm(pdMes)
	if lnNume < 1 || lnNume > c.Total || c.CanceladaEm(pdMes) {
		return 0
	}
	return c.Valor * Centavos(c.Copias)
}

// Pagas conta as parcelas ate a fatura do mes, inclusive
func (c CompraParcelada) Pagas(pdMes time.Time) int {
	return min(max(c.NumeroEm(pdMes), 0), c.Total)
}

// Restante e o que ainda vem nas faturas depois do mes
func (c CompraParcelada) Restante(pdMes time.Time) Centavos {
	if c.CanceladaEm(pdMes) {
		return 0
	}
	return c.Valor * Centavos(c.Copias*(c.Total-c.Pagas(pdMes)))
}

// ValorTotal e o preco da compra (todas as parcelas, todas as copias)
func (c CompraParcelada) ValorTotal() Centavos {
	return c.Valor * Centavos(c.Total*c.Copias)
}

// IDs de todas as parcelas importadas da compra
func (c CompraParcelada) IDs() []int64 {
	laIDs := make([]int64, 0, len(c.Parcelas))
	for _, loParc := range c.Parcelas {
		laIDs = append(laIDs, loParc.ID)
	}
	return laIDs
}

// Repetidas devolve os ids que sobram quando a mesma parcela aparece mais de uma vez na fatura:
// fica a primeira gravada (menor id) de cada numero.
func (c CompraParcelada) Repetidas() []int64 {
	loVist := map[int]bool{}
	laParc := append([]ParcelaCompra{}, c.Parcelas...)
	sort.Slice(laParc, func(i, j int) bool { return laParc[i].ID < laParc[j].ID })
	laRepe := []int64{}
	for _, loParc := range laParc {
		if loVist[loParc.Numero] {
			laRepe = append(laRepe, loParc.ID)
			continue
		}
		loVist[loParc.Numero] = true
	}
	return laRepe
}

func mesesEntre(pdDe, pdAte time.Time) int {
	return (pdAte.Year()-pdDe.Year())*12 + int(pdAte.Month()) - int(pdDe.Month())
}

// chaveCompra identifica a compra pela linha de qualquer uma das parcelas: mesmo lugar, mesmo
// numero de parcelas e mesma fatura de inicio. O valor desempata depois (pertoValor).
func chaveCompra(poTran Transacao) (string, int, time.Time, bool) {
	if poTran.Tipo != Debito {
		return "", 0, time.Time{}, false
	}
	lnAtua, lnTota, llOk := Parcela(poTran.Descricao)
	if !llOk {
		return "", 0, time.Time{}, false
	}
	ldInic := poTran.Referencia().AddDate(0, -(lnAtua - 1), 0)
	lcChav := fmt.Sprintf("%s|%d|%s", NomeEstabelecimento(poTran.Descricao), lnTota, ldInic.Format("2006-01"))
	return lcChav, lnAtua, ldInic, true
}

// pertoValor: a 1a parcela as vezes leva o centavo do arredondamento (405,98 e depois 405,97)
func pertoValor(pnA, pnB Centavos) bool {
	lnDife := pnA - pnB
	if lnDife < 0 {
		lnDife = -lnDife
	}
	return lnDife <= max(100, max(pnA, pnB)/50)
}

// SemParcela tira o "Parcela N/M" (e o " - 2/3" do Pix no credito) da descricao
func SemParcela(pcDesc string) string {
	lcDesc := oReParcSufi.ReplaceAllString(pcDesc, "")
	return strings.TrimSpace(oReParcCurt.ReplaceAllString(lcDesc, ""))
}

// ComprasParceladas agrupa as parcelas em compras. A mesma parcela duas vezes na mesma fatura
// (importacao repetida, ou duas compras identicas no mesmo dia) vira Copias, e nao duas compras:
// so a pessoa sabe qual dos dois e, e a tela pergunta.
func ComprasParceladas(paTran []Transacao) []CompraParcelada {
	type grupo struct {
		esta   string
		total  int
		inicio time.Time
		parc   []ParcelaCompra
	}
	loIdx := map[string]*grupo{}
	laGrup := []*grupo{}
	for _, loTran := range paTran {
		lcChav, lnAtua, ldInic, llOk := chaveCompra(loTran)
		if !llOk {
			continue
		}
		loGrup, llExis := loIdx[lcChav]
		if !llExis {
			_, lnTota, _ := Parcela(loTran.Descricao)
			loGrup = &grupo{esta: NomeEstabelecimento(loTran.Descricao), total: lnTota, inicio: ldInic}
			loIdx[lcChav] = loGrup
			laGrup = append(laGrup, loGrup)
		}
		loGrup.parc = append(loGrup.parc, ParcelaCompra{
			ID: loTran.ID, Numero: lnAtua, Mes: loTran.Referencia(), Data: loTran.Data,
			Valor: -loTran.Valor, Descricao: loTran.Descricao, CategoriaID: loTran.CategoriaID,
		})
	}

	laComp := []CompraParcelada{}
	for _, loGrup := range laGrup {
		// mesmo lugar, mesmas parcelas e mesmo inicio, mas valor bem diferente: outra compra
		sort.SliceStable(loGrup.parc, func(i, j int) bool { return loGrup.parc[i].Valor < loGrup.parc[j].Valor })
		lnIni := 0
		for i := 1; i <= len(loGrup.parc); i++ {
			if i < len(loGrup.parc) && pertoValor(loGrup.parc[lnIni].Valor, loGrup.parc[i].Valor) {
				continue
			}
			laComp = append(laComp, montarCompra(loGrup.esta, loGrup.total, loGrup.inicio, loGrup.parc[lnIni:i]))
			lnIni = i
		}
	}
	marcarCanceladas(laComp, paTran)
	sort.SliceStable(laComp, func(i, j int) bool {
		if !laComp[i].Termina().Equal(laComp[j].Termina()) {
			return laComp[i].Termina().After(laComp[j].Termina())
		}
		if laComp[i].Valor != laComp[j].Valor {
			return laComp[i].Valor > laComp[j].Valor
		}
		return laComp[i].ID < laComp[j].ID
	})
	return laComp
}

// marcarCanceladas: estorno da mesma loja com o valor da compra inteira (ou do que faltava) e
// compra cancelada, e as parcelas dela param de ser projetadas. Estorno de uma parcela so nao conta.
func marcarCanceladas(paComp []CompraParcelada, paTran []Transacao) {
	for _, loTran := range paTran {
		if loTran.Natureza != NatEstorno {
			continue
		}
		lcLoja := LojaDoEstorno(loTran.Descricao)
		ldMes := loTran.Referencia()
		for i := range paComp {
			loComp := &paComp[i]
			if loComp.Estabelecimento != lcLoja || ldMes.Before(loComp.Inicio) || !loComp.Cancelada.IsZero() {
				continue
			}
			lnFalt := loComp.Valor * Centavos(loComp.Copias*(loComp.Total-loComp.Pagas(ldMes)+1))
			if pertoValor(loTran.Valor, loComp.ValorTotal()) || pertoValor(loTran.Valor, lnFalt) {
				loComp.Cancelada = ldMes
				break
			}
		}
	}
}

func montarCompra(pcEsta string, pnTota int, pdInic time.Time, paParc []ParcelaCompra) CompraParcelada {
	laParc := append([]ParcelaCompra{}, paParc...)
	sort.SliceStable(laParc, func(i, j int) bool {
		if laParc[i].Numero != laParc[j].Numero {
			return laParc[i].Numero < laParc[j].Numero
		}
		return laParc[i].ID < laParc[j].ID
	})

	loComp := CompraParcelada{
		ID: laParc[0].ID, Estabelecimento: pcEsta, Total: pnTota, Inicio: pdInic, Copias: 1, Parcelas: laParc,
	}
	loPorN := map[int]int{}
	for _, loParc := range laParc {
		loComp.ID = min(loComp.ID, loParc.ID)
		loPorN[loParc.Numero]++
		loComp.Copias = max(loComp.Copias, loPorN[loParc.Numero])
	}
	// valor da parcela: o da mais recente (o centavo do arredondamento costuma vir na 1a)
	loUlti := laParc[len(laParc)-1]
	loComp.Valor = loUlti.Valor
	loComp.Descricao = SemParcela(loUlti.Descricao)
	loComp.CategoriaID = loUlti.CategoriaID
	return loComp
}

// HerdarCategoria: a parcela que chega na fatura seguinte (a 4/12 depois da 3/12) entra com a
// categoria que a compra ja tem. Vale mais que a regra: foi a pessoa que decidiu aquela compra.
// Devolve quantas receberam categoria.
func HerdarCategoria(paNova, paExis []Transacao) int {
	type conhecida struct {
		valor Centavos
		cate  int64
	}
	loConh := map[string][]conhecida{}
	for _, loComp := range ComprasParceladas(paExis) {
		if loComp.CategoriaID == nil {
			continue
		}
		lcChav := fmt.Sprintf("%s|%d|%s", loComp.Estabelecimento, loComp.Total, loComp.Inicio.Format("2006-01"))
		loConh[lcChav] = append(loConh[lcChav], conhecida{loComp.Valor, *loComp.CategoriaID})
	}

	lnCont := 0
	for i := range paNova {
		lcChav, _, _, llOk := chaveCompra(paNova[i])
		if !llOk {
			continue
		}
		for _, loItem := range loConh[lcChav] {
			if pertoValor(loItem.valor, -paNova[i].Valor) {
				lnCate := loItem.cate
				paNova[i].CategoriaID = &lnCate
				lnCont++
				break
			}
		}
	}
	return lnCont
}
