package financas

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// Estabelecimento agrupa os gastos de um mesmo lugar: "no BH gastei X em N compras"
type Estabelecimento struct {
	Nome        string
	CategoriaID *int64
	Total       Centavos
	Quantidade  int
}

var (
	oReParcSufi = regexp.MustCompile(`(?i)\s*-?\s*\bparc(?:ela)?\.?\s*\d{1,2}\s*/\s*\d{1,2}\b.*$`)
	oReEspa     = regexp.MustCompile(`\s+`)
	// Nubank: "Pix no Crédito - LOJA - 2/3" -> parcela no fim, sem a palavra "Parcela"
	oReParcCurt = regexp.MustCompile(`\s+-\s+\d{1,2}/\d{1,2}\s*$`)
	// meio de pagamento na frente do nome: o estabelecimento e o que vem depois
	oReMeio = regexp.MustCompile(`(?i)^(pix|boleto|ted|doc|transfer[eê]ncia)( no cr[eé]dito| enviad[oa]| recebid[oa])?\s+-\s+`)
)

// prefixos de maquininha/intermediador: "PG *LOJA", "MP *LOJA", "EC *LOJA" -> o nome real vem depois
var aPrefInte = map[string]bool{"PG": true, "PAG": true, "MP": true, "EC": true, "PP": true, "SQ": true, "EBN": true, "DL": true}

// NomeEstabelecimento limpa a descricao da fatura para agrupar o mesmo lugar:
// "Supermercados Bh" e "SUPERMERCADOS BH" viram o mesmo; "Ifood *Restaurante X" vira "IFOOD";
// "Loja X - Parcela 2/10" vira "LOJA X".
func NomeEstabelecimento(pcDesc string) string {
	lcNome := oReParcSufi.ReplaceAllString(pcDesc, "")
	lcNome = oReParcCurt.ReplaceAllString(lcNome, "")
	lcNome = oReMeio.ReplaceAllString(strings.TrimSpace(lcNome), "")
	lcNome = strings.ToUpper(strings.TrimSpace(lcNome))

	if lcAnte, lcDepo, llTem := strings.Cut(lcNome, "*"); llTem {
		lcAnte, lcDepo = strings.TrimSpace(lcAnte), strings.TrimSpace(lcDepo)
		if aPrefInte[lcAnte] && lcDepo != "" {
			lcNome = lcDepo
		} else if lcAnte != "" {
			lcNome = lcAnte
		}
	}

	// tira codigo/numero solto no fim ("UBER TRIP 8842" -> "UBER TRIP")
	laPala := strings.Fields(lcNome)
	for len(laPala) > 1 && soDigitos(laPala[len(laPala)-1]) {
		laPala = laPala[:len(laPala)-1]
	}
	lcNome = oReEspa.ReplaceAllString(strings.Join(laPala, " "), " ")

	// o nome real some no corte do "*": "MERCADO*MERCADOLIVRE" virava "MERCADO" (e a IA lia supermercado)
	lcComp := compacto(pcDesc)
	for _, loApel := range aApelidos {
		if strings.Contains(lcComp, loApel.trecho) {
			return loApel.nome
		}
	}
	return lcNome
}

// apelidos de loja que a fatura escreve de varios jeitos
var aApelidos = []struct{ trecho, nome string }{
	{"MERCADOLIVRE", "MERCADO LIVRE"},
	{"MERCADOLIBRE", "MERCADO LIVRE"},
}

// compacto deixa so letras e digitos, em maiuscula e sem acento: "Mercado*Mercadolivre" e
// "MERCADO LIVRE" viram o mesmo trecho
func compacto(pcText string) string {
	var loBuff strings.Builder
	for _, lcChar := range util.NormText(pcText) {
		if unicode.IsLetter(lcChar) || unicode.IsDigit(lcChar) {
			loBuff.WriteRune(lcChar)
		}
	}
	return loBuff.String()
}

// lojas que vendem de tudo: a mesma loja pode ser jogo, roupa ou mercado. Cada compra e
// perguntada a pessoa e nenhuma vira regra.
var aMarketplaces = []string{
	"MERCADOLIVRE", "MERCADOLIBRE", "SHOPEE", "ALIEXPRESS", "AMAZON", "MAGALU", "MAGAZINELUIZA",
	"AMERICANAS", "CASASBAHIA", "TEMU",
}

// "Amazon Prime", "Amazon Music"... sao assinatura, nao a loja
var aForaMarketplace = []string{"PRIME", "MUSIC", "KINDLE", "AWS", "AUDIBLE"}

// Marketplace diz se a descricao (ou o padrao de uma regra) e de loja que vende de tudo
func Marketplace(pcDesc string) bool {
	lcComp := compacto(pcDesc)
	for _, lcFora := range aForaMarketplace {
		if strings.Contains(lcComp, lcFora) {
			return false
		}
	}
	for _, lcLoja := range aMarketplaces {
		if strings.Contains(lcComp, lcLoja) {
			return true
		}
	}
	return false
}

// lojas que todo mundo sabe o que vendem. A mesma lista esta na migration 010 (LIKE), para as
// compras ja importadas: mudou aqui, muda la numa migration nova.
var aLojasConhecidas = []struct{ trecho, categoria string }{
	{"STEAM", "Jogos"}, {"KABUM", "Jogos"}, {"NUUVEM", "Jogos"}, {"PLAYSTATION", "Jogos"},
	{"XBOX", "Jogos"}, {"NINTENDO", "Jogos"}, {"EPICGAMES", "Jogos"}, {"RIOTGAMES", "Jogos"},
	{"BLIZZARD", "Jogos"}, {"BATTLENET", "Jogos"}, {"UBISOFT", "Jogos"}, {"G2A", "Jogos"},
	{"ENEBA", "Jogos"}, {"GREENMAN", "Jogos"}, {"GOGCOM", "Jogos"}, {"PICHAU", "Jogos"},
	{"TERABYTE", "Jogos"},
}

// CategoriaConhecida devolve o nome da categoria de uma loja conhecida ("" quando nao e).
// So vale se a familia tiver a categoria com esse nome; quem nao tem segue para a IA.
func CategoriaConhecida(pcDesc string) string {
	lcComp := compacto(pcDesc)
	for _, loLoja := range aLojasConhecidas {
		if strings.Contains(lcComp, loLoja.trecho) {
			return loLoja.categoria
		}
	}
	return ""
}

func soDigitos(pcText string) bool {
	for _, lcChar := range pcText {
		if !unicode.IsDigit(lcChar) && lcChar != '-' && lcChar != '.' {
			return false
		}
	}
	return true
}

// PorEstabelecimento soma as saidas por lugar, do maior para o menor
func PorEstabelecimento(paTran []Transacao) []Estabelecimento {
	loIdx := map[string]int{}
	laEsta := []Estabelecimento{}
	for _, loTran := range paTran {
		if loTran.Tipo != Debito || loTran.Natureza != NatNormal {
			continue // pagamento de fatura saindo da conta nao e lugar onde se gastou
		}
		lcNome := NomeEstabelecimento(loTran.Descricao)
		lnPos, llExis := loIdx[lcNome]
		if !llExis {
			lnPos = len(laEsta)
			loIdx[lcNome] = lnPos
			laEsta = append(laEsta, Estabelecimento{Nome: lcNome, CategoriaID: loTran.CategoriaID})
		}
		laEsta[lnPos].Total += -loTran.Valor
		laEsta[lnPos].Quantidade++
	}
	sort.SliceStable(laEsta, func(i, j int) bool { return laEsta[i].Total > laEsta[j].Total })
	return laEsta
}
