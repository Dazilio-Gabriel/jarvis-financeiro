package financas

import (
	"context"
	"strings"
	"testing"
	"time"
)

func idc(pnID int64) *int64 { return &pnID }

func meta(pnValo Centavos) *Centavos { return &pnValo }

// resumoDe monta um resumo so com o que os alertas leem
func resumoDe(paCate ...ResumoCategoria) Resumo {
	loResu := Resumo{PorCategoria: paCate}
	for _, loCate := range paCate {
		loResu.Saidas += loCate.Total
	}
	return loResu
}

func compra(pnCate int64, pcDesc string, pnValo Centavos) Transacao {
	loTran := Transacao{Descricao: pcDesc, Valor: -pnValo, Tipo: Debito, Data: time.Date(2026, 10, 14, 0, 0, 0, 0, time.Local)}
	if pnCate != 0 {
		loTran.CategoriaID = idc(pnCate)
	}
	return loTran
}

func tipos(paAler []Alerta) []string {
	laTipo := make([]string, 0, len(paAler))
	for _, loAler := range paAler {
		laTipo = append(laTipo, loAler.Tipo+":"+loAler.Categoria)
	}
	return laTipo
}

func TestAlertasOrcamento(t *testing.T) {
	casos := []struct {
		nome      string
		total     Centavos
		orcamento *Centavos
		tipo      string // "" = nenhum alerta
		gravidade string
	}{
		{"estourou", 152310, meta(140000), AlertaEstourou, GravidadeAlta},
		{"no limite exato nao e estouro, e perto", 140000, meta(140000), AlertaPerto, GravidadeMedia},
		{"80% ja avisa", 112000, meta(140000), AlertaPerto, GravidadeMedia},
		{"79% ainda nao", 110600, meta(140000), "", ""},
		{"sem meta nao tem alerta de orcamento", 999900, nil, "", ""},
		{"meta zerada e ignorada (dividiria por zero)", 5000, meta(0), "", ""},
	}
	for _, c := range casos {
		laAler := Alertas(resumoDe(ResumoCategoria{CategoriaID: idc(1), Nome: "Mercado", Total: c.total, Orcamento: c.orcamento}), nil, nil, nil)
		if c.tipo == "" {
			if len(laAler) != 0 {
				t.Errorf("%s: esperado nenhum alerta, veio %v", c.nome, tipos(laAler))
			}
			continue
		}
		if len(laAler) != 1 || laAler[0].Tipo != c.tipo || laAler[0].Gravidade != c.gravidade {
			t.Errorf("%s: veio %+v", c.nome, laAler)
		}
	}
}

func TestAlertaEstourouDizQuantoPassou(t *testing.T) {
	laAler := Alertas(resumoDe(ResumoCategoria{CategoriaID: idc(1), Nome: "Mercado", Total: 152310, Orcamento: meta(140000)}), nil, nil, nil)
	if len(laAler) != 1 {
		t.Fatalf("alertas = %v", tipos(laAler))
	}
	loAler := laAler[0]
	// o texto e lido pelo assistente e copiado na resposta: os tres valores tem que estar certos
	for _, lcTrec := range []string{"R$ 1.523,10", "R$ 1.400,00", "108%", "R$ 123,10"} {
		if !strings.Contains(loAler.Texto, lcTrec) {
			t.Errorf("texto %q sem %q", loAler.Texto, lcTrec)
		}
	}
	if loAler.Valor != 152310 || loAler.Referencia != 140000 {
		t.Errorf("valor/referencia = %d/%d", loAler.Valor, loAler.Referencia)
	}
}

func TestAlertaCategoriaAcimaDoNormal(t *testing.T) {
	mes := func(pnLaze Centavos) Resumo {
		return resumoDe(ResumoCategoria{CategoriaID: idc(5), Nome: "Lazer", Total: pnLaze})
	}
	casos := []struct {
		nome   string
		atual  Centavos
		antes  []Resumo
		alerta bool
	}{
		{"dobro da media", 60000, []Resumo{mes(30000), mes(28000), mes(32000)}, true},
		{"50% a mais e o limite", 45000, []Resumo{mes(30000), mes(30000), mes(30000)}, true},
		{"49% a mais nao", 44700, []Resumo{mes(30000), mes(30000), mes(30000)}, false},
		{"triplo, mas so R$ 60 a mais: troco", 9000, []Resumo{mes(3000), mes(3000), mes(3000)}, false},
		{"um mes so de historico nao e padrao", 90000, []Resumo{mes(30000), {}, {}}, false},
		{"mes sem dado nao entra na media", 60000, []Resumo{mes(30000), mes(30000), {}}, true},
		{"categoria que nao existia antes nao tem normal", 60000, []Resumo{
			resumoDe(ResumoCategoria{CategoriaID: idc(9), Nome: "Outros", Total: 10000}),
			resumoDe(ResumoCategoria{CategoriaID: idc(9), Nome: "Outros", Total: 10000}),
		}, false},
	}
	for _, c := range casos {
		laAler := Alertas(mes(c.atual), c.antes, nil, nil)
		if llTem := len(laAler) == 1 && laAler[0].Tipo == AlertaCategoriaAlta; llTem != c.alerta {
			t.Errorf("%s: alertas = %v", c.nome, tipos(laAler))
		}
	}
}

func TestAlertaCompraAtipica(t *testing.T) {
	// historico de Moradia: contas pequenas e o aluguel todo mes
	laHist := []Transacao{
		compra(4, "VIVO FIBRA INTERNET", 10990), compra(4, "EDP ENERGIA", 21000),
		compra(4, "PIX ENVIADO - ALUGUEL", 140000),
		compra(4, "VIVO FIBRA INTERNET", 10990), compra(4, "EDP ENERGIA", 19500),
		compra(4, "PIX ENVIADO - ALUGUEL", 140000),
	}
	loResu := resumoDe(ResumoCategoria{CategoriaID: idc(4), Nome: "Moradia", Total: 500000})

	casos := []struct {
		nome   string
		compra Transacao
		alerta bool
	}{
		{"geladeira nova: 14x a mediana", compra(4, "MAGAZINE ELETRO - GELADEIRA", 289900), true},
		{"aluguel de sempre nao e atipico", compra(4, "PIX ENVIADO - ALUGUEL", 140000), false},
		{"aluguel reajustado segue sendo conta fixa", compra(4, "PIX ENVIADO - ALUGUEL", 155000), false},
		{"compra pequena nunca e atipica", compra(4, "LOJA NOVA", 14900), false},
		{"so o dobro da mediana nao basta", compra(4, "LOJA NOVA", 40000), false},
		{"parcela 2 em diante ja foi avisada", compra(4, "MAGAZINE ELETRO - Parcela 2/10", 289900), false},
		{"primeira parcela avisa", compra(4, "MAGAZINE ELETRO - Parcela 1/10", 289900), true},
		{"categoria sem historico nao tem padrao", compra(7, "CURSO NOVO", 289900), false},
	}
	for _, c := range casos {
		laAler := Alertas(loResu, nil, []Transacao{c.compra}, laHist)
		if llTem := len(laAler) == 1 && laAler[0].Tipo == AlertaCompraAtipica; llTem != c.alerta {
			t.Errorf("%s: alertas = %v", c.nome, tipos(laAler))
		}
	}

	// estorno e pagamento de fatura nao sao compra, por maior que sejam
	loEsto := compra(4, "Estorno de compra", 900000)
	loEsto.Natureza = NatEstorno
	loPaga := compra(4, "Pagamento de fatura", 900000)
	loPaga.Natureza = NatPagamento
	if laAler := Alertas(loResu, nil, []Transacao{loEsto, loPaga}, laHist); len(laAler) != 0 {
		t.Errorf("estorno/pagamento viraram alerta: %v", tipos(laAler))
	}
}

func TestCompraEstornadaNoMesNaoViraAlerta(t *testing.T) {
	laHist := []Transacao{
		compra(4, "VIVO FIBRA", 10990), compra(4, "EDP ENERGIA", 21000), compra(4, "VIVO FIBRA", 10990),
		compra(4, "EDP ENERGIA", 19500), compra(4, "CONDOMINIO", 30000),
	}
	loGela := compra(4, "MAGAZINE ELETRO", 289900)
	loEsto := Transacao{Descricao: `Estorno de "Magazine Eletro"`, Valor: 289900, Tipo: Credito, Natureza: NatEstorno, CategoriaID: idc(4)}
	// o estorno zerou Moradia no mes: o resumo nem lista a categoria (HAVING gasto > 0)
	loAnte := resumoDe(ResumoCategoria{CategoriaID: idc(4), Nome: "Moradia", Total: 60000})

	if laAler := Alertas(Resumo{}, []Resumo{loAnte}, []Transacao{loGela, loEsto}, laHist); len(laAler) != 0 {
		t.Errorf("compra devolvida virou alerta: %v", tipos(laAler))
	}

	// duas geladeiras e um estorno so: uma delas continua sendo gasto, com o nome vindo do mes anterior
	laAler := Alertas(Resumo{}, []Resumo{loAnte}, []Transacao{loGela, loGela, loEsto}, laHist)
	if len(laAler) != 1 || laAler[0].Categoria != "Moradia" || laAler[0].Titulo != "Compra fora do padrão em Moradia" {
		t.Errorf("alertas = %+v", laAler)
	}

	// categoria que nao aparece em resumo nenhum: titulo inteiro, nunca "em " solto
	loSumi := compra(4, "LOJA NOVA", 289900)
	laAler = Alertas(Resumo{}, nil, []Transacao{loSumi}, laHist)
	if len(laAler) != 1 || laAler[0].Categoria == "" || strings.HasSuffix(laAler[0].Titulo, " ") {
		t.Errorf("alertas = %+v", laAler)
	}
}

func TestAlertasOrdemELimite(t *testing.T) {
	// 10 categorias: 9 perto do limite e 1 estourada no fim da lista
	laCate := []ResumoCategoria{}
	for lnIdx := int64(1); lnIdx <= 9; lnIdx++ {
		laCate = append(laCate, ResumoCategoria{CategoriaID: idc(lnIdx), Nome: "Perto", Total: 9000, Orcamento: meta(10000)})
	}
	laCate = append(laCate, ResumoCategoria{CategoriaID: idc(10), Nome: "Estourada", Total: 12000, Orcamento: meta(10000)})

	laAler := Alertas(resumoDe(laCate...), nil, nil, nil)
	if len(laAler) != nMaxAlertas {
		t.Fatalf("esperado o teto de %d alertas, veio %d", nMaxAlertas, len(laAler))
	}
	if laAler[0].Tipo != AlertaEstourou {
		t.Errorf("o alerta grave tem que vir primeiro, veio %s", laAler[0].Tipo)
	}
}

func TestMediana(t *testing.T) {
	laValo := []Centavos{500, 100, 300}
	if lnMedi := mediana(laValo); lnMedi != 300 {
		t.Errorf("impar: %d", lnMedi)
	}
	if laValo[0] != 500 {
		t.Error("mediana reordenou o slice de quem chamou")
	}
	if lnMedi := mediana([]Centavos{100, 200, 300, 400}); lnMedi != 250 {
		t.Errorf("par: %d", lnMedi)
	}
}

// fonteFalsa responde por periodo, como o repositorio faria
type fonteFalsa struct {
	resumos map[string]Resumo
	listas  map[string][]Transacao
	pedidos []string
}

func (f *fonteFalsa) Resumo(_ context.Context, pdDe, pdAte time.Time) (Resumo, error) {
	f.pedidos = append(f.pedidos, "resumo "+pdDe.Format("2006-01-02")+" "+pdAte.Format("2006-01-02"))
	return f.resumos[pdDe.Format("2006-01")], nil
}

func (f *fonteFalsa) Listar(_ context.Context, poFilt Filtro) ([]Transacao, error) {
	f.pedidos = append(f.pedidos, "listar "+poFilt.De.Format("2006-01-02")+" "+poFilt.Ate.Format("2006-01-02"))
	if !poFilt.SemLimite {
		return nil, context.Canceled // com limite a mediana sairia de uma amostra cortada
	}
	return f.listas[poFilt.De.Format("2006-01")], nil
}

func TestAlertasDoMesBuscaOsPeriodosCertos(t *testing.T) {
	loFont := &fonteFalsa{
		resumos: map[string]Resumo{
			"2026-10": resumoDe(ResumoCategoria{CategoriaID: idc(1), Nome: "Mercado", Total: 150000, Orcamento: meta(140000)}),
		},
		listas: map[string][]Transacao{},
	}
	// dia no meio do mes: a funcao tem que alinhar para o mes inteiro
	laAler, err := AlertasDoMes(context.Background(), loFont, time.Date(2026, 10, 29, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	if len(laAler) != 1 || laAler[0].Tipo != AlertaEstourou {
		t.Errorf("alertas = %v", tipos(laAler))
	}

	laEspe := []string{
		"resumo 2026-10-01 2026-10-31",
		"resumo 2026-09-01 2026-09-30",
		"resumo 2026-08-01 2026-08-31",
		"resumo 2026-07-01 2026-07-31",
		"listar 2026-10-01 2026-10-31",
		"listar 2026-07-01 2026-09-30",
	}
	if strings.Join(loFont.pedidos, "|") != strings.Join(laEspe, "|") {
		t.Errorf("pedidos = %v", loFont.pedidos)
	}
}
