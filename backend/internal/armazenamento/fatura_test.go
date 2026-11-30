package armazenamento

import (
	"testing"
	"time"
)

// novembro no print: "Nubank" e "Nubank Cartão" apareciam como dois cartoes
func TestJuntarCartoes(t *testing.T) {
	ldSete := time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local)
	ldNove := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
	laJunt := JuntarCartoes([]Fatura{
		{Conta: "Nubank", Compras: 421205, Estornos: 20635, Pagamentos: 81001, Desde: ldNove},
		{Conta: "Nubank Cartão", SaldoAnterior: 81874, Compras: 69948, Estornos: 20635, Pagamentos: 352270, Desde: ldSete},
		{Conta: "Inter Cartão", Compras: 100, Desde: ldNove},
	})
	if len(laJunt) != 2 {
		t.Fatalf("cartoes = %+v; esperado Nubank junto e Inter separado", laJunt)
	}
	loNuba := laJunt[0]
	if loNuba.Conta != "Nubank Cartão" || !loNuba.Desde.Equal(ldSete) || loNuba.Compras != 491153 ||
		loNuba.Pagamentos != 433271 || loNuba.SaldoAnterior != 81874 {
		t.Errorf("Nubank junto = %+v", loNuba)
	}
}
