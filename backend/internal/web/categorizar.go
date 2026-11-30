package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/armazenamento"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/assistente"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// ComCategorizador liga o "Categorizar com IA" (mesmo modelo do chat, em modo JSON)
func (s *Servidor) ComCategorizador(poMode assistente.ModeloJSON) *Servidor {
	s.catIA = poMode
	return s
}

// pendencia e um estabelecimento com compras ainda sem categoria. Em loja que vende de tudo
// (Mercado Livre, Shopee...) e uma compra so: cada uma pode ser uma coisa, entao cada uma e
// perguntada, e a resposta nao vira regra.
type pendencia struct {
	Chave           string `json:"chave"` // o estabelecimento; no marketplace, "compra-<id>"
	Estabelecimento string `json:"estabelecimento"`
	Compras         int    `json:"compras"`
	TotalCentavos   int64  `json:"total_centavos"`
	Exemplo         string `json:"exemplo"`
	Marketplace     bool   `json:"marketplace"`
	Data            string `json:"data,omitempty"`     // marketplace: quando foi a compra
	Parcelas        int    `json:"parcelas,omitempty"` // marketplace parcelado: em quantas vezes
	transacoes      []int64
}

// pendencias agrupa por estabelecimento as saidas sem categoria, do maior gasto para o menor.
// Marketplace sai por compra: as parcelas de uma compra juntas, a compra a vista sozinha.
func (s *Servidor) pendencias(r *http.Request) ([]*pendencia, error) {
	laTran, err := s.dados(r).Listar(r.Context(), financas.Filtro{SemCategoria: true, SemLimite: true, Tipo: financas.Debito})
	if err != nil {
		return nil, err
	}
	loIdx := map[string]*pendencia{}
	laPend := []*pendencia{}
	laMark := []financas.Transacao{}
	for _, loTran := range laTran {
		if loTran.Natureza != financas.NatNormal {
			continue // pagamento de fatura na conta nao e gasto a categorizar
		}
		if financas.Marketplace(loTran.Descricao) {
			laMark = append(laMark, loTran)
			continue
		}
		lcNome := financas.NomeEstabelecimento(loTran.Descricao)
		loPend, llExis := loIdx[lcNome]
		if !llExis {
			loPend = &pendencia{Chave: lcNome, Estabelecimento: lcNome, Exemplo: loTran.Descricao}
			loIdx[lcNome] = loPend
			laPend = append(laPend, loPend)
		}
		loPend.Compras++
		loPend.TotalCentavos += int64(-loTran.Valor)
		loPend.transacoes = append(loPend.transacoes, loTran.ID)
	}

	loParc := map[int64]bool{}
	for _, loComp := range financas.ComprasParceladas(laMark) {
		ldPrim := loComp.Parcelas[0].Data
		for _, loItem := range loComp.Parcelas {
			loParc[loItem.ID] = true
			if loItem.Data.Before(ldPrim) {
				ldPrim = loItem.Data
			}
		}
		laPend = append(laPend, &pendencia{
			Chave: fmt.Sprintf("compra-%d", loComp.ID), Estabelecimento: loComp.Estabelecimento,
			Compras: len(loComp.Parcelas), TotalCentavos: int64(loComp.ValorTotal()),
			Exemplo: loComp.Descricao, Marketplace: true, Data: util.FormISO(ldPrim),
			Parcelas: loComp.Total, transacoes: loComp.IDs(),
		})
	}
	for _, loTran := range laMark {
		if loParc[loTran.ID] {
			continue
		}
		laPend = append(laPend, &pendencia{
			Chave: fmt.Sprintf("compra-%d", loTran.ID), Estabelecimento: financas.NomeEstabelecimento(loTran.Descricao),
			Compras: 1, TotalCentavos: int64(-loTran.Valor), Exemplo: loTran.Descricao, Marketplace: true,
			Data: util.FormISO(loTran.Data), transacoes: []int64{loTran.ID},
		})
	}
	sort.SliceStable(laPend, func(i, j int) bool { return laPend[i].TotalCentavos > laPend[j].TotalCentavos })
	return laPend, nil
}

// aplicar grava a decisao: categoria em cada compra do estabelecimento e uma regra para as
// proximas faturas ja entrarem categorizadas. Regra mais longa ganha prioridade (mais especifica).
func (s *Servidor) aplicar(r *http.Request, poPend *pendencia, pnCate int64, poRegr map[string]bool) (bool, error) {
	loDado := s.dados(r)
	for _, lnTran := range poPend.transacoes {
		lnCate := pnCate
		if err := loDado.Categorizar(r.Context(), lnTran, &lnCate); err != nil {
			return false, err
		}
	}
	lcPadr := util.NormText(poPend.Estabelecimento)
	if poPend.Marketplace || len(lcPadr) < 3 || poRegr[lcPadr] {
		// marketplace: a proxima compra la pode ser outra coisa. Padrao curto casaria com meio
		// mundo; e regra repetida nao ajuda
		return false, nil
	}
	if _, err := loDado.CriarRegra(r.Context(), financas.RegraCategoria{
		Padrao: lcPadr, CategoriaID: pnCate, Prioridade: len(lcPadr),
	}); err != nil {
		return false, err
	}
	poRegr[lcPadr] = true
	return true, nil
}

func (s *Servidor) regrasExistentes(r *http.Request) (map[string]bool, error) {
	laRegr, err := s.dados(r).ListarRegras(r.Context())
	if err != nil {
		return nil, err
	}
	loRegr := map[string]bool{}
	for _, loItem := range laRegr {
		loRegr[util.NormText(loItem.Padrao)] = true
	}
	return loRegr, nil
}

// listarPendencias: o que ainda esta sem categoria (a tela pergunta ao usuario)
func (s *Servidor) listarPendencias(w http.ResponseWriter, r *http.Request) {
	laPend, err := s.pendencias(r)
	if err != nil {
		erroInterno(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{"pendencias": laPend})
}

// categorizarIA classifica com o modelo tudo o que esta sem categoria. O que o modelo reconhece
// vira categoria + regra; o resto volta como pendencia para o usuario decidir.
func (s *Servidor) categorizarIA(w http.ResponseWriter, r *http.Request) {
	if s.catIA == nil {
		erroJSON(w, http.StatusServiceUnavailable, "IA desligada: configure GROQ_API_KEY")
		return
	}
	// mesma cota do chat: a IA gratuita e uma so para o site inteiro
	lcUsua := strconv.FormatInt(usuarioDe(r).ID, 10)
	if s.limChat.bloqueado(lcUsua) {
		erroJSON(w, http.StatusTooManyRequests, "limite de uso da IA por hora atingido, tente mais tarde")
		return
	}
	s.limChat.registrar(lcUsua)

	laPend, err := s.pendencias(r)
	if err != nil {
		erroInterno(w, err)
		return
	}
	laCate, err := s.dados(r).ListarCategorias(r.Context())
	if err != nil {
		erroInterno(w, err)
		return
	}
	laNome := make([]string, 0, len(laCate))
	loIDCa := map[string]int64{}
	for _, loCate := range laCate {
		if loCate.Nome == "Entrada" {
			continue // categoria de dinheiro que entra; aqui so classificamos gasto
		}
		laNome = append(laNome, loCate.Nome)
		loIDCa[loCate.Nome] = loCate.ID
	}
	// loja conhecida (Steam -> Jogos) nao gasta IA; marketplace nem vai para a IA: a pessoa decide
	loPorN := map[string]string{}
	for lcNome := range loIDCa {
		loPorN[util.NormText(lcNome)] = lcNome
	}
	loMapa := map[string]string{}
	laEsta := make([]string, 0, len(laPend))
	for _, loPend := range laPend {
		if loPend.Marketplace {
			continue
		}
		if lcCate, llTem := loPorN[util.NormText(financas.CategoriaConhecida(loPend.Exemplo))]; llTem {
			loMapa[loPend.Chave] = lcCate
			continue
		}
		laEsta = append(laEsta, loPend.Estabelecimento)
	}

	if len(laEsta) > 0 {
		loSuge, lnToke, err := assistente.SugerirCategorias(r.Context(), s.catIA, laEsta, laNome)
		if err != nil {
			erroJSON(w, http.StatusBadGateway, "a IA nao conseguiu responder agora, tente de novo")
			return
		}
		s.auth.RegistrarUsoIA(r.Context(), usuarioDe(r).ID, lnToke)
		for lcEsta, lcCate := range loSuge {
			loMapa[lcEsta] = lcCate // fora do marketplace a chave e o proprio estabelecimento
		}
	}

	loRegr, err := s.regrasExistentes(r)
	if err != nil {
		erroInterno(w, err)
		return
	}
	lnComp, lnRegr := 0, 0
	loPorC := map[string]int{}
	laFalt := []*pendencia{}
	for _, loPend := range laPend {
		lcCate, llOk := loMapa[loPend.Chave]
		if !llOk {
			laFalt = append(laFalt, loPend)
			continue
		}
		llNova, err := s.aplicar(r, loPend, loIDCa[lcCate], loRegr)
		if err != nil {
			erroInterno(w, err)
			return
		}
		if llNova {
			lnRegr++
		}
		lnComp += loPend.Compras
		loPorC[lcCate] += loPend.Compras
	}

	responderJSON(w, http.StatusOK, map[string]any{
		"categorizadas":  lnComp,
		"regras_criadas": lnRegr,
		"por_categoria":  loPorC,
		"pendencias":     laFalt,
	})
}

// responderPendencia: o usuario diz a categoria de um estabelecimento que a IA nao reconheceu
func (s *Servidor) responderPendencia(w http.ResponseWriter, r *http.Request) {
	var loCorp struct {
		Chave           string `json:"chave"`
		Estabelecimento string `json:"estabelecimento"` // cliente antigo, sem chave
		CategoriaID     int64  `json:"categoria_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&loCorp); err != nil || loCorp.CategoriaID == 0 {
		erroJSON(w, http.StatusBadRequest, "informe chave e categoria_id")
		return
	}
	if loCorp.Chave == "" {
		loCorp.Chave = loCorp.Estabelecimento
	}
	if loCorp.Chave == "" {
		erroJSON(w, http.StatusBadRequest, "informe chave e categoria_id")
		return
	}
	laPend, err := s.pendencias(r)
	if err != nil {
		erroInterno(w, err)
		return
	}
	loRegr, err := s.regrasExistentes(r)
	if err != nil {
		erroInterno(w, err)
		return
	}
	for _, loPend := range laPend {
		if loPend.Chave != loCorp.Chave {
			continue
		}
		// a regra sai pelo CriarRegra, que recusa categoria de outra familia
		if _, err := s.aplicar(r, loPend, loCorp.CategoriaID, loRegr); err != nil {
			if errors.Is(err, armazenamento.ErrCategoriaAlheia) {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			erroInterno(w, err)
			return
		}
		responderJSON(w, http.StatusOK, map[string]int{"categorizadas": loPend.Compras})
		return
	}
	erroJSON(w, http.StatusNotFound, "nenhuma compra sem categoria com essa chave")
}

var oReCor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (s *Servidor) criarCategoria(w http.ResponseWriter, r *http.Request) {
	var loCorp struct {
		Nome string `json:"nome"`
		Cor  string `json:"cor"`
	}
	if err := json.NewDecoder(r.Body).Decode(&loCorp); err != nil {
		erroJSON(w, http.StatusBadRequest, "json invalido")
		return
	}
	loCorp.Nome = strings.TrimSpace(loCorp.Nome)
	if loCorp.Nome == "" || len([]rune(loCorp.Nome)) > 40 {
		erroJSON(w, http.StatusBadRequest, "nome da categoria: de 1 a 40 caracteres")
		return
	}
	if !oReCor.MatchString(loCorp.Cor) { // cor vira CSS na tela: so aceita #RRGGBB
		laCate, err := s.dados(r).ListarCategorias(r.Context())
		if err != nil {
			erroInterno(w, err)
			return
		}
		loCorp.Cor = financas.ProximaCor(laCate)
	}
	lnID, err := s.dados(r).CriarCategoria(r.Context(), loCorp.Nome, loCorp.Cor)
	if errors.Is(err, armazenamento.ErrCategoriaExiste) {
		erroJSON(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		erroInterno(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, map[string]any{"id": lnID, "nome": loCorp.Nome, "cor": loCorp.Cor})
}

func (s *Servidor) apagarRegra(w http.ResponseWriter, r *http.Request) {
	lnID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "id invalido")
		return
	}
	if err := s.dados(r).ApagarRegra(r.Context(), lnID); err != nil {
		erroInterno(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// moverCategoria aplica a proposta que o usuario confirmou no chat: todas as compras dos
// estabelecimentos vao para a categoria (criada se nao existir) e as regras sao trocadas.
// So roda pelo clique do usuario; o modelo nao tem como chamar esta rota.
func (s *Servidor) moverCategoria(w http.ResponseWriter, r *http.Request) {
	var loCorp struct {
		Estabelecimentos []string `json:"estabelecimentos"`
		Categoria        string   `json:"categoria"`
	}
	if err := json.NewDecoder(r.Body).Decode(&loCorp); err != nil {
		erroJSON(w, http.StatusBadRequest, "json invalido")
		return
	}
	loCorp.Categoria = strings.TrimSpace(loCorp.Categoria)
	if loCorp.Categoria == "" || len([]rune(loCorp.Categoria)) > 40 || len(loCorp.Estabelecimentos) == 0 || len(loCorp.Estabelecimentos) > 50 {
		erroJSON(w, http.StatusBadRequest, "informe a categoria e de 1 a 50 estabelecimentos")
		return
	}
	ctx := r.Context()
	loDado := s.dados(r)

	// categoria: a que ja existe com esse nome (ignorando caixa e acento), ou uma nova
	laCate, err := loDado.ListarCategorias(ctx)
	if err != nil {
		erroInterno(w, err)
		return
	}
	var lnCate int64
	for _, loCate := range laCate {
		if util.NormText(loCate.Nome) == util.NormText(loCorp.Categoria) {
			lnCate = loCate.ID
		}
	}
	if lnCate == 0 {
		if lnCate, err = loDado.CriarCategoria(ctx, loCorp.Categoria, financas.ProximaCor(laCate)); err != nil {
			erroInterno(w, err)
			return
		}
	}

	loAlvo := map[string]bool{}
	for _, lcEsta := range loCorp.Estabelecimentos {
		loAlvo[util.NormText(lcEsta)] = true
	}
	laTran, err := loDado.Listar(ctx, financas.Filtro{SemLimite: true, Tipo: financas.Debito})
	if err != nil {
		erroInterno(w, err)
		return
	}
	lnMuda := 0
	for _, loTran := range laTran {
		if !loAlvo[util.NormText(financas.NomeEstabelecimento(loTran.Descricao))] {
			continue
		}
		lnId := lnCate
		if err := loDado.Categorizar(ctx, loTran.ID, &lnId); err != nil {
			erroInterno(w, err)
			return
		}
		lnMuda++
	}

	// regra antiga do estabelecimento sai; a nova manda as proximas faturas para a categoria certa
	laRegr, err := loDado.ListarRegras(ctx)
	if err != nil {
		erroInterno(w, err)
		return
	}
	for _, loRegr := range laRegr {
		if loAlvo[util.NormText(loRegr.Padrao)] {
			if err := loDado.ApagarRegra(ctx, loRegr.ID); err != nil {
				erroInterno(w, err)
				return
			}
		}
	}
	for lcPadr := range loAlvo {
		if len(lcPadr) < 3 || financas.Marketplace(lcPadr) {
			continue // marketplace: move o que ja existe, mas a proxima compra la e perguntada
		}
		if _, err := loDado.CriarRegra(ctx, financas.RegraCategoria{
			Padrao: lcPadr, CategoriaID: lnCate, Prioridade: len(lcPadr),
		}); err != nil {
			erroInterno(w, err)
			return
		}
	}

	responderJSON(w, http.StatusOK, map[string]any{"categorizadas": lnMuda, "categoria_id": lnCate})
}
