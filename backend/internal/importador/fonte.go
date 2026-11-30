// Package importador traz transacoes de fora para dentro do sistema
package importador

import (
	"context"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// Fonte e qualquer origem de transacoes: CSV hoje, Open Finance depois.
// Trocar de origem vira escrever um arquivo novo, nao refatorar o que existe.
type Fonte interface {
	Importar(ctx context.Context) ([]financas.Transacao, error)
	Nome() string
}

// Categorizador aplica as regras na descricao e devolve a categoria, ou nil
type Categorizador struct {
	regras []financas.RegraCategoria
	porNom map[string]int64 // nome normalizado da categoria -> id, para as lojas conhecidas
}

func NovoCategorizador(paRegr []financas.RegraCategoria) *Categorizador {
	return &Categorizador{regras: paRegr}
}

// ComCategorias liga as lojas conhecidas (Steam, Kabum -> Jogos) para as categorias da familia
func (c *Categorizador) ComCategorias(paCate []financas.Categoria) *Categorizador {
	c.porNom = map[string]int64{}
	for _, loCate := range paCate {
		c.porNom[util.NormText(loCate.Nome)] = loCate.ID
	}
	return c
}

// Classificar devolve a categoria da primeira regra que casar; sem regra, a da loja conhecida.
// As regras ja chegam ordenadas por prioridade decrescente do banco.
func (c *Categorizador) Classificar(pcDesc string) *int64 {
	for _, loRegr := range c.regras {
		if loRegr.Casa(pcDesc) {
			lnCate := loRegr.CategoriaID
			return &lnCate
		}
	}
	if lcNome := financas.CategoriaConhecida(pcDesc); lcNome != "" {
		if lnCate, llTem := c.porNom[util.NormText(lcNome)]; llTem {
			return &lnCate
		}
	}
	return nil
}

// AplicarEm categoriza todas as transacoes que ainda nao tem categoria
func (c *Categorizador) AplicarEm(paTran []financas.Transacao) int {
	lnCont := 0
	for i := range paTran {
		if paTran[i].CategoriaID != nil {
			continue
		}
		if loCate := c.Classificar(paTran[i].Descricao); loCate != nil {
			paTran[i].CategoriaID = loCate
			lnCont++
		}
	}
	return lnCont
}
