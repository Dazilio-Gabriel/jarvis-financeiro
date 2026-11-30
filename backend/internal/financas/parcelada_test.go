package financas

import (
	"testing"
	"time"
)

func mes(pnAno int, pnMes time.Month) time.Time {
	return time.Date(pnAno, pnMes, 1, 0, 0, 0, 0, time.Local)
}

// parcela da fatura do Nubank: valor negativo (saida) e o mes da fatura em MesRef
func parcela(pnID int64, pcDesc string, pnValo Centavos, pdMes time.Time) Transacao {
	return Transacao{ID: pnID, Descricao: pcDesc, Valor: -pnValo, Tipo: Debito, Data: pdMes.AddDate(0, 0, 4), MesRef: pdMes}
}

func TestComprasParceladasJuntaAsFaturas(t *testing.T) {
	laTran := []Transacao{
		parcela(10, "Mercado*Mercadolivre - Parcela 1/12", 40598, mes(2026, time.September)), // centavo do arredondamento
		parcela(20, "Mercado*Mercadolivre - Parcela 2/12", 40597, mes(2026, time.October)),
		parcela(30, "Mercado*Mercadolivre - Parcela 3/12", 40597, mes(2026, time.November)),
		{ID: 40, Descricao: "Supermercados Bh", Valor: -9000, Tipo: Debito}, // a vista: fica de fora
	}
	laComp := ComprasParceladas(laTran)
	if len(laComp) != 1 {
		t.Fatalf("compras = %+v; esperado 1 compra com 3 parcelas", laComp)
	}
	loComp := laComp[0]
	ldNov := mes(2026, time.November)
	if loComp.ID != 10 || loComp.Estabelecimento != "MERCADO LIVRE" || loComp.Valor != 40597 || loComp.Copias != 1 {
		t.Errorf("compra = %+v", loComp)
	}
	if !loComp.Inicio.Equal(mes(2026, time.September)) || !loComp.Termina().Equal(mes(2027, time.August)) {
		t.Errorf("inicio %v termina %v; esperado set/26 a ago/27", loComp.Inicio, loComp.Termina())
	}
	if loComp.NumeroEm(ldNov) != 3 || loComp.NoMes(ldNov) != 40597 || loComp.Restante(ldNov) != 9*40597 {
		t.Errorf("em nov: parcela %d, no mes %d, falta %d", loComp.NumeroEm(ldNov), loComp.NoMes(ldNov), loComp.Restante(ldNov))
	}
	if loComp.Descricao != "Mercado*Mercadolivre" {
		t.Errorf("descricao = %q; esperado sem o Parcela N/M", loComp.Descricao)
	}
	// projecao: parcela que ainda nao foi importada tambem conta
	if loComp.NoMes(mes(2027, time.March)) != 40597 || loComp.NoMes(mes(2027, time.September)) != 0 {
		t.Error("projecao errada fora dos meses importados")
	}
}

func TestComprasParceladasRepetidaNaFatura(t *testing.T) {
	ldNov := mes(2026, time.November)
	laTran := []Transacao{
		parcela(7, "Mercado*Mercadolivre - Parcela 3/12", 40597, ldNov),
		parcela(9, "Mercado*Mercadolivre - Parcela 3/12", 40597, ldNov),
		parcela(5, "Mercado*Mercadolivre - Parcela 2/12", 40597, mes(2026, time.October)),
	}
	laComp := ComprasParceladas(laTran)
	if len(laComp) != 1 {
		t.Fatalf("compras = %d; a repetida e copia da mesma compra, nao outra compra", len(laComp))
	}
	loComp := laComp[0]
	if loComp.Copias != 2 || loComp.NoMes(ldNov) != 2*40597 {
		t.Errorf("copias = %d, no mes = %d; esperado 2 e o dobro da parcela", loComp.Copias, loComp.NoMes(ldNov))
	}
	if laRepe := loComp.Repetidas(); len(laRepe) != 1 || laRepe[0] != 9 {
		t.Errorf("repetidas = %v; esperado so o id 9 (fica a primeira gravada)", laRepe)
	}
}

func TestComprasParceladasSeparaCompras(t *testing.T) {
	ldNov := mes(2026, time.November)
	laTran := []Transacao{
		parcela(1, "Kabum - Parcela 2/10", 30000, ldNov),
		parcela(2, "Kabum - Parcela 2/10", 12000, ldNov),                        // outro valor: outra compra
		parcela(3, "Kabum - Parcela 1/10", 30000, ldNov),                        // comecou em outro mes
		parcela(4, "Pix no Crédito - DLocal Brasil - 1/3", 5000, ldNov),         // Pix parcelado do Nubank
		{ID: 5, Descricao: "Kabum - Parcela 3/10", Valor: 30000, Tipo: Credito}, // estorno nao e parcela
	}
	laComp := ComprasParceladas(laTran)
	if len(laComp) != 4 {
		t.Fatalf("compras = %d (%+v); esperado 4", len(laComp), laComp)
	}
	for _, loComp := range laComp {
		if loComp.Copias != 1 {
			t.Errorf("%s %d: copias = %d", loComp.Estabelecimento, loComp.Valor, loComp.Copias)
		}
	}
}

func TestHerdarCategoria(t *testing.T) {
	lnJogo := int64(7)
	loExis := parcela(30, "Mercado*Mercadolivre - Parcela 3/12", 40597, mes(2026, time.November))
	loExis.CategoriaID = &lnJogo

	laNova := []Transacao{
		parcela(0, "Mercado*Mercadolivre - Parcela 4/12", 40597, mes(2026, time.December)),
		parcela(0, "Mercado*Mercadolivre - Parcela 1/2", 8000, mes(2026, time.December)), // outra compra
		parcela(0, "Supermercados Bh", 9000, mes(2026, time.December)),
	}
	if lnQtde := HerdarCategoria(laNova, []Transacao{loExis}); lnQtde != 1 {
		t.Errorf("herdaram %d; esperado 1", lnQtde)
	}
	if laNova[0].CategoriaID == nil || *laNova[0].CategoriaID != lnJogo {
		t.Error("a 4/12 nao herdou a categoria da compra")
	}
	if laNova[1].CategoriaID != nil || laNova[2].CategoriaID != nil {
		t.Error("compra nova herdou categoria de outra compra")
	}
}

func TestMarketplaceELojasConhecidas(t *testing.T) {
	casosMark := map[string]bool{
		"Mercado*Mercadolivre - Parcela 3/12": true,
		"MERCADOLIVRE*3PRODUTOS":              true,
		"AMAZON MARKETPLACE":                  true,
		"Shopee *Loja":                        true,
		"Amazon Prime Canais":                 false, // assinatura
		"Supermercados Bh":                    false,
		"Mercado Pago *Padaria":               false,
	}
	for lcDesc, llEspe := range casosMark {
		if Marketplace(lcDesc) != llEspe {
			t.Errorf("Marketplace(%q) = %v", lcDesc, !llEspe)
		}
	}

	casosLoja := map[string]string{
		"Steamgames.com 4259522": "Jogos",
		"KaBuM!":                 "Jogos",
		"Kabum - Parcela 2/10":   "Jogos",
		"Microsoft*Xbox":         "Jogos",
		"Supermercados Bh":       "",
	}
	for lcDesc, lcEspe := range casosLoja {
		if lcSaid := CategoriaConhecida(lcDesc); lcSaid != lcEspe {
			t.Errorf("CategoriaConhecida(%q) = %q, esperado %q", lcDesc, lcSaid, lcEspe)
		}
	}
}

func TestRegraNaoPegaMarketplace(t *testing.T) {
	loMerc := RegraCategoria{Padrao: "MERCADO", CategoriaID: 2}
	if loMerc.Casa("Mercado*Mercadolivre - Parcela 3/12") {
		t.Error(`regra "MERCADO" (supermercado) pegou compra do Mercado Livre`)
	}
	if !loMerc.Casa("SUPERMERCADO EXTRA") {
		t.Error(`regra "MERCADO" deixou de pegar supermercado`)
	}
	if !(RegraCategoria{Padrao: "mercadolivre"}).Casa("MERCADOLIVRE*3PRODUTOS") {
		t.Error("regra que cita o marketplace tem que valer")
	}
}
