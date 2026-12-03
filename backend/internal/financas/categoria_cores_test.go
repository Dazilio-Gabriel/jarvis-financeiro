package financas

import (
	"strings"
	"testing"
)

// o caso real que motivou a regra: Jogos (magenta) e Lazer (rosa) eram as cores mais parecidas da
// paleta e estavam entre as categorias com mais gasto
func TestCoresPorUsoDaAsMaisDistintasParaQuemMaisGasta(t *testing.T) {
	laCate := []Categoria{
		{ID: 1, Nome: "Alimentação", Cor: "#e2552d"},
		{ID: 2, Nome: "Mercado", Cor: "#2a78d6"},
		{ID: 4, Nome: "Moradia", Cor: "#eda100"},
		{ID: 7, Nome: "Lazer", Cor: "#e87ba4"},
		{ID: 9, Nome: "Entrada", Cor: "#7d8b98"},
		{ID: 10, Nome: "Outros", Cor: "#a1978f"},
		{ID: 20, Nome: "DividaMesPassado", Cor: "#b36b3a"},
		{ID: 21, Nome: "Jogos", Cor: "#c05ab0"},
	}
	loGast := map[int64]Centavos{1: 138200, 2: 78648, 4: 479129, 7: 160016, 10: 999999, 20: 300425, 21: 597858}

	loMuda := CoresPorUso(laCate, loGast)
	loFina := map[string]string{}
	for _, loCate := range laCate {
		lcCor := loCate.Cor
		if lcNova, llMuda := loMuda[loCate.ID]; llMuda {
			lcCor = lcNova
		}
		loFina[loCate.Nome] = lcCor
	}

	// ordem de gasto: Jogos, Moradia, Divida, Lazer, Alimentacao, Mercado
	laEspe := map[string]string{
		"Jogos": PaletaCategorias[0], "Moradia": PaletaCategorias[1], "DividaMesPassado": PaletaCategorias[2],
		"Lazer": PaletaCategorias[3], "Alimentação": PaletaCategorias[4], "Mercado": PaletaCategorias[5],
	}
	for lcNome, lcEspe := range laEspe {
		if loFina[lcNome] != lcEspe {
			t.Errorf("%s ficou com %s, esperado %s", lcNome, loFina[lcNome], lcEspe)
		}
	}
	// "Outros" tem o maior gasto e mesmo assim continua cinza: nao e identidade
	if loFina["Outros"] != "#a1978f" || loFina["Entrada"] != "#7d8b98" {
		t.Errorf("as categorias cinza foram pintadas: Outros %s, Entrada %s", loFina["Outros"], loFina["Entrada"])
	}
	if loFina["Jogos"] == loFina["Lazer"] {
		t.Error("Jogos e Lazer com a mesma cor")
	}
}

func TestCoresPorUsoSoDevolveOQueMuda(t *testing.T) {
	laCate := []Categoria{
		{ID: 1, Nome: "A", Cor: PaletaCategorias[0]},
		{ID: 2, Nome: "B", Cor: strings.ToUpper(PaletaCategorias[1])}, // caixa diferente nao e cor diferente
	}
	if loMuda := CoresPorUso(laCate, map[int64]Centavos{1: 500, 2: 100}); len(loMuda) != 0 {
		t.Errorf("ja estava na ordem certa e mudou: %v", loMuda)
	}
	// sem gasto nenhum, a ordem de cor que ja existia fica: rodar duas vezes nao repinta
	if loMuda := CoresPorUso(laCate, nil); len(loMuda) != 0 {
		t.Errorf("sem gasto repintou: %v", loMuda)
	}
	// inverteu o gasto: as duas trocam
	if loMuda := CoresPorUso(laCate, map[int64]Centavos{1: 100, 2: 500}); loMuda[1] != PaletaCategorias[1] || loMuda[2] != PaletaCategorias[0] {
		t.Errorf("gasto invertido: %v", loMuda)
	}
}

func TestCoresPorUsoAlemDaPaletaViraCinza(t *testing.T) {
	laCate := []Categoria{}
	loGast := map[int64]Centavos{}
	// duas categorias a mais do que cores na paleta: as duas com menos gasto ficam cinza
	for i := range len(PaletaCategorias) + 2 {
		laCate = append(laCate, Categoria{ID: int64(i + 1), Cor: "#123456"})
		loGast[int64(i+1)] = Centavos(1000 - i)
	}
	loMuda := CoresPorUso(laCate, loGast)
	if loMuda[int64(len(laCate))] != CorNeutra || loMuda[1] != PaletaCategorias[0] {
		t.Errorf("1a = %s, ultima = %s", loMuda[1], loMuda[int64(len(laCate))])
	}
}
