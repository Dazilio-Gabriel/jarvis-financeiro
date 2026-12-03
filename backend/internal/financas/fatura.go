package financas

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// Natureza separa do gasto e da renda o que e so dinheiro mudando de lugar. Mesmos valores da
// coluna transacoes.natureza (migration 011).
const (
	NatNormal    = ""
	NatPagamento = "pagamento" // pagamento da fatura: nem gasto nem renda (o gasto ja e a compra)
	NatEstorno   = "estorno"   // compra devolvida no cartao: abate o gasto, nao e renda
)

// DiaFechamento e o dia em que a fatura do Nubank fecha (vence dia 15, fecha 7 dias antes).
// O site e de um usuario so, com Nubank; outro cartao, outro dia.
const DiaFechamento = 8

// DiaVencimento e o dia em que a fatura do Nubank vence, no mes que da nome a ela
const DiaVencimento = 15

// PeriodoFatura devolve o primeiro e o ultimo dia de compra da fatura que vence em pdMes: do dia 8
// do mes anterior ao dia 7 do proprio mes. A compra do dia 8 ja e da fatura seguinte.
func PeriodoFatura(pdMes time.Time) (time.Time, time.Time) {
	ldMes := util.InicMes(pdMes)
	return ldMes.AddDate(0, -1, DiaFechamento-1), ldMes.AddDate(0, 0, DiaFechamento-2)
}

// AjusteParaValor devolve o saldo inicial que faz a fatura calculada bater com o valor que a
// pessoa leu no app do banco. pnCalc ja inclui o saldo inicial de hoje (pnAtua).
func AjusteParaValor(pnApp, pnCalc, pnAtua Centavos) Centavos {
	return pnAtua + (pnApp - pnCalc)
}

// FaturaAberta e o mes (de vencimento) da fatura que ainda recebe compras hoje. Depois dela sao
// faturas futuras: so parcelas e Pix agendados, sem o saldo da anterior, que ainda vai ser pago.
func FaturaAberta(pdHoje time.Time) time.Time {
	ldMes := util.InicMes(pdHoje)
	if pdHoje.Day() >= DiaFechamento {
		ldMes = ldMes.AddDate(0, 1, 0)
	}
	return ldMes
}

// "Pagamento recebido" na fatura; "Pagamento de fatura" no extrato da conta
var oRePagFatu = regexp.MustCompile(`(?i)^\s*(pagamento recebido|pagamento (de|da) fatura|pgto\.? fatura|pagto\.? fatura)`)

// NaturezaDe classifica a linha. No cartao, todo credito que nao e pagamento e estorno
// ("Estorno de...", "Crédito de Confiança de...", IOF devolvido).
func NaturezaDe(pcDesc string, poTipo Tipo, llCart bool) string {
	if oRePagFatu.MatchString(pcDesc) {
		return NatPagamento
	}
	if llCart && poTipo == Credito {
		return NatEstorno
	}
	return NatNormal
}

var (
	oReEntreAspa = regexp.MustCompile(`"([^"]+)"`)
	oReEntrePare = regexp.MustCompile(`\(([^)]+)\)`)
	oRePrefEsto  = regexp.MustCompile(`(?i)^\s*(estorno|cr[eé]dito|dep[oó]sito)( de confian[cç]a)?( de)?( compra)?\s+`)
)

// LojaDoEstorno acha a loja da compra devolvida: `Estorno de "Vivo Lj"`, `Estorno de compra
// (Amazon Prime)`, `Crédito de Confiança de "G2a.Com"`. O estorno herda a categoria dela.
func LojaDoEstorno(pcDesc string) string {
	if laAcha := oReEntreAspa.FindStringSubmatch(pcDesc); laAcha != nil {
		return NomeEstabelecimento(laAcha[1])
	}
	if laAcha := oReEntrePare.FindStringSubmatch(pcDesc); laAcha != nil {
		return NomeEstabelecimento(laAcha[1])
	}
	return NomeEstabelecimento(oRePrefEsto.ReplaceAllString(pcDesc, ""))
}

// Conciliacao e o que muda quando a fatura do arquivo passa a ser a fatura do mes no sistema
type Conciliacao struct {
	Novas  []Transacao // estao no arquivo e nao no sistema
	Iguais []Transacao // ja estavam: ficam com a categoria que tinham; origem e natureza sao acertadas
	Sobram []Transacao // estavam no sistema e nao estao no arquivo, ou sao copia repetida
}

// ConciliarFatura compara a fatura do arquivo com o que o sistema tem no mesmo mes de fatura.
// O arquivo e a verdade: a fatura aberta exportada de novo (ou em outro formato) traz as mesmas
// compras com outra data na linha da parcela, e o hash sozinho deixava tudo em dobro.
// paBanc sao as transacoes do sistema naquele mes de fatura; pcConta, o cartao do arquivo.
func ConciliarFatura(paArqu, paBanc []Transacao, pcConta string) Conciliacao {
	loConc := Conciliacao{Novas: []Transacao{}, Iguais: []Transacao{}, Sobram: []Transacao{}}
	llUsad := make([]bool, len(paBanc))
	llAcha := make([]bool, len(paArqu))

	// 1a passada: mesma linha (hash). 2a: mesma descricao e valor, data diferente.
	casar := func(chave func(Transacao) string) {
		loLivr := map[string][]int{}
		for i, loBanc := range paBanc {
			if !llUsad[i] {
				lcChav := chave(loBanc)
				loLivr[lcChav] = append(loLivr[lcChav], i)
			}
		}
		for j, loArqu := range paArqu {
			if llAcha[j] {
				continue
			}
			lcChav := chave(loArqu)
			if laPos := loLivr[lcChav]; len(laPos) > 0 {
				i := laPos[0]
				loLivr[lcChav] = laPos[1:]
				llUsad[i], llAcha[j] = true, true
				loIgua := paBanc[i]
				loIgua.Conta, loIgua.MesRef, loIgua.Natureza = loArqu.Conta, loArqu.MesRef, loArqu.Natureza
				if loIgua.CategoriaID == nil {
					loIgua.CategoriaID = loArqu.CategoriaID // a que a pessoa deu vale; sem ela, a da regra
				}
				loConc.Iguais = append(loConc.Iguais, loIgua)
			}
		}
	}
	casar(func(t Transacao) string { return t.HashExterno })
	casar(chaveLinha)

	loNoArq := map[string]bool{}
	for j, loArqu := range paArqu {
		loNoArq[chaveLinha(loArqu)] = true
		if !llAcha[j] {
			loConc.Novas = append(loConc.Novas, loArqu)
		}
	}
	for i, loBanc := range paBanc {
		if llUsad[i] {
			continue
		}
		// sai: copia de uma linha do arquivo, ou linha importada deste cartao que o arquivo nao tem.
		// Lancamento manual e linha de outro cartao no mesmo mes ficam.
		llDest := MesmoCartao(loBanc.Conta, pcConta)
		llArqu := loBanc.Fonte == "csv" || loBanc.Fonte == "xlsx" || loBanc.Fonte == "ofx"
		if loNoArq[chaveLinha(loBanc)] || (llDest && llArqu) {
			loConc.Sobram = append(loConc.Sobram, loBanc)
		}
	}

	// a categoria da copia que saiu passa para a que fica (ou para a linha nova que a substitui)
	loCate := map[string]*int64{}
	for _, loSobr := range loConc.Sobram {
		if loSobr.CategoriaID != nil {
			loCate[util.NormText(SemParcela(loSobr.Descricao))] = loSobr.CategoriaID
		}
	}
	for _, laList := range [][]Transacao{loConc.Iguais, loConc.Novas} {
		for i := range laList {
			if laList[i].CategoriaID == nil {
				laList[i].CategoriaID = loCate[util.NormText(SemParcela(laList[i].Descricao))]
			}
		}
	}
	return loConc
}

// MesmoCartao: "Nubank" (nome digitado numa importacao antiga) e "Nubank Cartão" (o que a
// importacao da) sao o mesmo cartao; conta vazia e importacao antiga sem nome. "Nubank Conta"
// (extrato) nao e cartao.
func MesmoCartao(pcA, pcB string) bool {
	lcA, lcB := util.NormText(pcA), util.NormText(pcB)
	if lcA == lcB || lcA == "" || lcB == "" {
		return true
	}
	if strings.HasSuffix(lcA, " CONTA") || strings.HasSuffix(lcB, " CONTA") {
		return false
	}
	return strings.Fields(lcA)[0] == strings.Fields(lcB)[0]
}

// chaveLinha e a linha sem a data: descricao normalizada, valor e tipo
func chaveLinha(poTran Transacao) string {
	return fmt.Sprintf("%s|%d|%s", strings.TrimSpace(util.NormText(poTran.Descricao)), poTran.Valor, poTran.Tipo)
}
