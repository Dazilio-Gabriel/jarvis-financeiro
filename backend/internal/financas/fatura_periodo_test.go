package financas

import (
	"testing"
	"time"
)

func data(pnAno int, pnMes time.Month, pnDia int) time.Time {
	return time.Date(pnAno, pnMes, pnDia, 0, 0, 0, 0, time.Local)
}

func TestPeriodoFatura(t *testing.T) {
	casos := []struct {
		nome    string
		mes     time.Time
		de, ate time.Time
	}{
		{"dezembro: de 08/11 a 07/12", data(2026, 12, 1), data(2026, 11, 8), data(2026, 12, 7)},
		{"janeiro atravessa o ano", data(2027, 1, 1), data(2026, 12, 8), data(2027, 1, 7)},
		{"marco pega fevereiro curto", data(2027, 3, 1), data(2027, 2, 8), data(2027, 3, 7)},
		{"qualquer dia do mes vale como o mes", data(2026, 12, 20), data(2026, 11, 8), data(2026, 12, 7)},
	}
	for _, c := range casos {
		ldDe, ldAte := PeriodoFatura(c.mes)
		if !ldDe.Equal(c.de) || !ldAte.Equal(c.ate) {
			t.Errorf("%s: %s a %s", c.nome, ldDe.Format("02/01/2006"), ldAte.Format("02/01/2006"))
		}
	}
}

// o periodo e a fatura aberta tem que contar a mesma historia: a compra de um dia cai na fatura
// que esta aberta naquele dia
func TestPeriodoBateComFaturaAberta(t *testing.T) {
	for _, ldDia := range []time.Time{
		data(2026, 12, 7), data(2026, 12, 8), data(2026, 12, 31), data(2027, 1, 1), data(2027, 1, 7), data(2027, 1, 8),
	} {
		ldDe, ldAte := PeriodoFatura(FaturaAberta(ldDia))
		if ldDia.Before(ldDe) || ldDia.After(ldAte) {
			t.Errorf("dia %s fora do periodo %s a %s da fatura aberta nele",
				ldDia.Format("02/01"), ldDe.Format("02/01"), ldAte.Format("02/01"))
		}
	}
}

func TestAjusteParaValor(t *testing.T) {
	casos := []struct {
		nome             string
		app, calc, atual Centavos
		espe             Centavos
	}{
		{"o app mostra 5 centavos a mais", 377613, 377608, 0, 5},
		{"ja batia: o ajuste nao muda", 377613, 377613, 5, 5},
		{"corrige um ajuste que tinha passado do ponto", 377613, 377708, 100, 5},
		{"o app mostra menos: ajuste negativo", 100000, 100850, 0, -850},
	}
	for _, c := range casos {
		if lnAjus := AjusteParaValor(c.app, c.calc, c.atual); lnAjus != c.espe {
			t.Errorf("%s: %d, esperado %d", c.nome, lnAjus, c.espe)
		}
	}
}
