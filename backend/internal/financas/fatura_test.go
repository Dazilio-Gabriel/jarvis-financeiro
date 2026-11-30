package financas

import (
	"testing"
	"time"
)

func TestNaturezaDe(t *testing.T) {
	casos := []struct {
		desc   string
		tipo   Tipo
		cartao bool
		espe   string
	}{
		{"Pagamento recebido", Credito, true, NatPagamento},
		{"Pagamento de fatura", Debito, false, NatPagamento}, // saindo da conta: nao e gasto de novo
		{`Crédito de Confiança de "Vivo Lj Es Lv23"`, Credito, true, NatEstorno},
		{"Estorno de compra (Amazon Prime)", Credito, true, NatEstorno},
		{"Transferência recebida - Salário", Credito, false, NatNormal}, // renda de verdade
		{"Supermercados Bh", Debito, true, NatNormal},
	}
	for _, c := range casos {
		if lcSaid := NaturezaDe(c.desc, c.tipo, c.cartao); lcSaid != c.espe {
			t.Errorf("NaturezaDe(%q) = %q, esperado %q", c.desc, lcSaid, c.espe)
		}
	}
}

func TestLojaDoEstorno(t *testing.T) {
	casos := map[string]string{
		`Crédito de Confiança de "Vivo Lj Es Lv23"`: "VIVO LJ ES LV23",
		`Estorno de "Vivo Lj Es Lv23" (Vivo)`:       "VIVO LJ ES LV23",
		"Estorno de compra (Amazon Prime)":          "AMAZON PRIME",
		`Depósito de Confiança de IOF de "G2a.Com"`: "G2A.COM",
		"Estorno de IOF de compra internacional":    "IOF DE COMPRA INTERNACIONAL",
	}
	for lcDesc, lcEspe := range casos {
		if lcSaid := LojaDoEstorno(lcDesc); lcSaid != lcEspe {
			t.Errorf("LojaDoEstorno(%q) = %q, esperado %q", lcDesc, lcSaid, lcEspe)
		}
	}
}

func linha(pnID int64, pcDesc string, pnValo Centavos, pnDia int, pcCont, pcFont string) Transacao {
	loTran := Transacao{
		ID: pnID, Descricao: pcDesc, Valor: -pnValo, Tipo: Debito, Data: time.Date(2026, 11, pnDia, 0, 0, 0, 0, time.Local),
		MesRef: mes(2026, time.December), Conta: pcCont, Fonte: pcFont,
	}
	loTran.GerarHash()
	return loTran
}

// a fatura aberta foi importada antes, com a linha da parcela em outra data: tudo em dobro
func TestConciliarFaturaTiraARepetida(t *testing.T) {
	lnJogo := int64(9)
	loAnti := linha(1, "Mercado*Mercadolivre - Parcela 3/12", 40597, 9, "", "csv") // conta vazia: import antigo
	loAnti.CategoriaID = &lnJogo
	loRepe := linha(2, "Mercado*Mercadolivre - Parcela 3/12", 40597, 8, "Nubank Cartão", "csv")
	loBanc := []Transacao{
		loAnti, loRepe,
		linha(3, "Wl *Steam Purchase", 8057, 29, "Nubank Cartão", "csv"),
		linha(4, "Padaria lancada a mao", 1500, 10, "", "manual"),         // manual fica
		linha(5, "Loja do outro cartao", 3000, 12, "Inter Cartão", "csv"), // outro cartao fica
		linha(6, "Compra que sumiu da fatura", 999, 12, "Nubank Cartão", "csv"),
	}
	loArqu := []Transacao{
		linha(0, "Mercado*Mercadolivre - Parcela 3/12", 40597, 8, "Nubank Cartão", "csv"),
		linha(0, "Wl *Steam Purchase", 8057, 29, "Nubank Cartão", "csv"),
		linha(0, "Ifood *Lanche", 4500, 30, "Nubank Cartão", "csv"),
	}

	loConc := ConciliarFatura(loArqu, loBanc, "Nubank Cartão")
	if len(loConc.Iguais) != 2 || len(loConc.Novas) != 1 || loConc.Novas[0].Descricao != "Ifood *Lanche" {
		t.Fatalf("iguais %d, novas %+v", len(loConc.Iguais), loConc.Novas)
	}
	lnSai := map[int64]bool{}
	for _, loSobr := range loConc.Sobram {
		lnSai[loSobr.ID] = true
	}
	if len(lnSai) != 2 || !lnSai[1] || !lnSai[6] {
		t.Errorf("saem %v; esperado a copia antiga (1) e a que sumiu da fatura (6)", lnSai)
	}
	// fica a do mesmo hash do arquivo, e a categoria que a pessoa deu na copia que saiu vai junto
	for _, loIgua := range loConc.Iguais {
		if loIgua.ID == 2 && (loIgua.CategoriaID == nil || *loIgua.CategoriaID != lnJogo) {
			t.Error("a categoria da copia apagada se perdeu")
		}
	}
}

func TestConciliarFaturaLevaCategoriaDaQueSaiu(t *testing.T) {
	lnJogo := int64(9)
	loAnti := linha(1, "Nuuvem *Nuuvem - Parcela 3/6", 7328, 9, "", "csv")
	loAnti.CategoriaID = &lnJogo
	loConc := ConciliarFatura(
		[]Transacao{linha(0, "Nuuvem *Nuuvem - Parcela 3/6", 7328, 8, "Nubank Cartão", "csv")},
		[]Transacao{loAnti}, "Nubank Cartão")
	if len(loConc.Iguais) != 1 || loConc.Iguais[0].CategoriaID == nil || *loConc.Iguais[0].CategoriaID != lnJogo {
		t.Errorf("conciliacao = %+v; a linha de outra data e a mesma compra e fica com a categoria", loConc)
	}
	if loConc.Iguais[0].Conta != "Nubank Cartão" || len(loConc.Sobram) != 0 {
		t.Errorf("import antigo sem conta tem que ganhar a conta do cartao: %+v", loConc.Iguais[0])
	}
}

// Vivo: 12x de R$ 333,25 cancelada com "Crédito de Confiança" do valor inteiro
func TestCompraCanceladaPorEstorno(t *testing.T) {
	ldOutu := mes(2026, time.October)
	loCanc := Transacao{ID: 9, Descricao: `Crédito de Confiança de "Vivo Lj Es Lv23"`, Valor: 399900,
		Tipo: Credito, Natureza: NatEstorno, MesRef: ldOutu}
	laTran := []Transacao{
		parcela(1, "Vivo Lj Es Lv23 - Parcela 1/12", 33325, ldOutu),
		parcela(2, "Vivo Lj Es Lv23 - Parcela 1/3", 9966, mes(2026, time.October)), // outra compra na Vivo
		loCanc,
	}
	ldDeze := mes(2026, time.December)
	for _, loComp := range ComprasParceladas(laTran) {
		switch loComp.Total {
		case 12:
			if !loComp.CanceladaEm(ldDeze) || loComp.NoMes(ldDeze) != 0 || loComp.Restante(ldDeze) != 0 {
				t.Errorf("compra estornada continua projetada: no mes %d, falta %d", loComp.NoMes(ldDeze), loComp.Restante(ldDeze))
			}
		case 3:
			if loComp.CanceladaEm(ldDeze) || loComp.NoMes(ldDeze) != 9966 {
				t.Error("o estorno da compra grande cancelou a compra pequena da mesma loja")
			}
		}
	}
}

func TestNoMesUsaOValorDaLinha(t *testing.T) {
	laComp := ComprasParceladas([]Transacao{
		parcela(1, "Loja - Parcela 1/3", 10001, mes(2026, time.October)), // o centavo do arredondamento
		parcela(2, "Loja - Parcela 2/3", 10000, mes(2026, time.November)),
	})
	if len(laComp) != 1 {
		t.Fatalf("compras = %d", len(laComp))
	}
	loComp := laComp[0]
	if loComp.NoMes(mes(2026, time.October)) != 10001 || loComp.NoMes(mes(2026, time.December)) != 10000 {
		t.Errorf("out %d, dez %d; esperado a linha real em out e a ultima parcela na projecao",
			loComp.NoMes(mes(2026, time.October)), loComp.NoMes(mes(2026, time.December)))
	}
}

// o print de novembro: parte da fatura como "Nubank" (conta digitada numa importacao antiga),
// parte como "Nubank Cartão", com os estornos nos dois
func TestConciliarFaturaJuntaNubankENubankCartao(t *testing.T) {
	loEsto := func(pnID int64, pnDia int, pcCont string) Transacao {
		loTran := Transacao{ID: pnID, Descricao: `Depósito de Confiança de "G2a.Com"`, Valor: 19937, Tipo: Credito,
			Natureza: NatEstorno, Data: time.Date(2026, 10, pnDia, 0, 0, 0, 0, time.Local),
			MesRef: mes(2026, time.December), Conta: pcCont, Fonte: "csv"}
		loTran.GerarHash()
		return loTran
	}
	loBanc := []Transacao{
		linha(1, "Ifood *Lanche", 4500, 20, "Nubank", "csv"),
		loEsto(2, 26, "Nubank"),
		loEsto(3, 27, "Nubank Cartão"), // a mesma, de outra exportacao
		linha(4, "Compra que nao esta na fatura", 4716, 12, "Nubank Cartão", "csv"),
		linha(5, "Linha do extrato da conta", 1000, 12, "Nubank Conta", "csv"), // nao e o cartao
	}
	loArqu := []Transacao{
		linha(0, "Ifood *Lanche", 4500, 20, "Nubank Cartão", "csv"),
		loEsto(0, 26, "Nubank Cartão"),
	}
	loConc := ConciliarFatura(loArqu, loBanc, "Nubank Cartão")

	lnSai := map[int64]bool{}
	for _, loSobr := range loConc.Sobram {
		lnSai[loSobr.ID] = true
	}
	if len(lnSai) != 2 || !lnSai[3] || !lnSai[4] {
		t.Errorf("saem %v; esperado o estorno repetido (3) e a compra que nao esta na fatura (4)", lnSai)
	}
	for _, loIgua := range loConc.Iguais {
		if loIgua.Conta != "Nubank Cartão" {
			t.Errorf("%q ficou na conta %q; tudo vira o mesmo cartao", loIgua.Descricao, loIgua.Conta)
		}
	}
	if len(loConc.Iguais) != 2 || len(loConc.Novas) != 0 {
		t.Errorf("iguais %d, novas %d; esperado 2 e 0", len(loConc.Iguais), len(loConc.Novas))
	}
}

func TestMesmoCartao(t *testing.T) {
	casos := []struct {
		a, b string
		espe bool
	}{
		{"Nubank", "Nubank Cartão", true},
		{"", "Nubank Cartão", true},
		{"nubank cartao", "Nubank Cartão", true},
		{"Nubank Conta", "Nubank Cartão", false},
		{"Inter Cartão", "Nubank Cartão", false},
	}
	for _, c := range casos {
		if MesmoCartao(c.a, c.b) != c.espe {
			t.Errorf("MesmoCartao(%q, %q) = %v", c.a, c.b, !c.espe)
		}
	}
}
