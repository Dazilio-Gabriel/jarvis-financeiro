package financas

import (
	"sort"
	"strings"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// Categoria agrupa gastos: Mercado, Transporte, Assinaturas
type Categoria struct {
	ID        int64
	Nome      string
	Orcamento *Centavos // ponteiro: distingue meta zerada de sem meta
	Cor       string    // #RRGGBB
}

func (c Categoria) TemOrcamento() bool {
	return c.Orcamento != nil
}

// RegraCategoria classifica pela descricao: "IFOOD" -> Alimentacao
type RegraCategoria struct {
	ID          int64
	Padrao      string
	CategoriaID int64
	Prioridade  int // desempata quando mais de uma casa; maior vence
}

// Casa diz se a descricao bate com o padrao, ignorando acento e caixa.
// Compra de marketplace so casa com regra que cite o marketplace: a regra "MERCADO" (supermercado)
// pegava "MERCADO*MERCADOLIVRE" e mandava jogo para o mercado.
func (r RegraCategoria) Casa(pcDesc string) bool {
	lcPadr := util.NormText(r.Padrao)
	if lcPadr == "" {
		return false
	}
	if Marketplace(pcDesc) && !Marketplace(lcPadr) {
		return false
	}
	return strings.Contains(util.NormText(pcDesc), lcPadr)
}

// PaletaCategorias e a ordem fixa de cores de categoria (familia de tons do painel JuditeVendas,
// com o laranja exato da marca). A ordem e o que importa: as primeiras sao as mais distintas entre
// si e vao para as categorias com mais gasto (CoresPorUso). Validada com o script do guia de
// visualizacao: vizinhas passam no piso de visao normal (15) e de daltonismo nos dois temas, e as
// 3 primeiras passam comparadas todas com todas. Vermelho por ultimo: e a cor de "estourou o
// orcamento". O hex gravado e o do tema claro; a tela troca pelo tom do tema escuro.
var PaletaCategorias = []string{
	"#2a78d6", "#e2552d", "#1baf7a", "#c05ab0", "#eda100", "#6250d6", "#6d8f1c", "#e87ba4",
	"#b36b3a", "#0f9bb0", "#008300", "#e34948",
}

// corNeutra: cinzas que nao sao identidade de categoria (Outros, Entrada, sem categoria)
func corNeutra(pcCor string) bool {
	switch strings.ToLower(pcCor) {
	case CorNeutra, CorSemCategoria, "#7d8b98":
		return true
	}
	return false
}

// CoresPorUso da as cores mais distintas para as categorias com mais gasto: a 1a em gasto leva a
// 1a cor da paleta, a 2a a 2a, e assim por diante. Sem isso, as categorias que mais aparecem
// juntas num grafico podiam cair em tons parecidos (Jogos e Lazer, magenta e rosa). Categoria
// cinza (Outros, Entrada) continua cinza; passou das cores da paleta, cinza tambem. Devolve so as
// que mudam de cor.
func CoresPorUso(paCate []Categoria, poGast map[int64]Centavos) map[int64]string {
	laOrde := []Categoria{}
	for _, loCate := range paCate {
		if !corNeutra(loCate.Cor) {
			laOrde = append(laOrde, loCate)
		}
	}
	// empate (inclusive sem gasto nenhum) fica na ordem de cor que ja tinha: nao repinta a toa
	sort.SliceStable(laOrde, func(i, j int) bool {
		if poGast[laOrde[i].ID] != poGast[laOrde[j].ID] {
			return poGast[laOrde[i].ID] > poGast[laOrde[j].ID]
		}
		return posicaoNaPaleta(laOrde[i].Cor) < posicaoNaPaleta(laOrde[j].Cor)
	})

	loMuda := map[int64]string{}
	for i, loCate := range laOrde {
		lcNova := CorNeutra
		if i < len(PaletaCategorias) {
			lcNova = PaletaCategorias[i]
		}
		if !strings.EqualFold(loCate.Cor, lcNova) {
			loMuda[loCate.ID] = lcNova
		}
	}
	return loMuda
}

func posicaoNaPaleta(pcCor string) int {
	for i, lcCor := range PaletaCategorias {
		if strings.EqualFold(lcCor, pcCor) {
			return i
		}
	}
	return len(PaletaCategorias) // cor fora da paleta vai para o fim do empate
}

const (
	// CorSemCategoria e neutra e clara: gasto sem categoria nao pode parecer uma categoria
	CorSemCategoria = "#c9c1b9"
	// CorNeutra e a de "Outros" e a de quando a paleta acaba (melhor repetir cinza que um tom)
	CorNeutra = "#a1978f"
)

// ProximaCor escolhe para uma categoria nova a primeira cor da paleta que a familia ainda nao
// usa. Esgotou: neutro (melhor repetir cinza do que um tom ja usado).
func ProximaCor(paCate []Categoria) string {
	loUsad := map[string]bool{}
	for _, loCate := range paCate {
		loUsad[strings.ToLower(loCate.Cor)] = true
	}
	for _, lcCor := range PaletaCategorias {
		if !loUsad[lcCor] {
			return lcCor
		}
	}
	return CorNeutra
}
