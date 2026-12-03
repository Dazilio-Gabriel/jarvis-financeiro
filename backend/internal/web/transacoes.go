package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/armazenamento"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/importador"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// transacaoDTO e o formato que sai no JSON.
// Valor vai em centavos (inteiro), nao formatado: quem formata e o front, que tem
// Intl.NumberFormat. String formatada no JSON impede ordenar e somar no cliente.
type transacaoDTO struct {
	ID            int64  `json:"id"`
	Data          string `json:"data"`
	Descricao     string `json:"descricao"`
	ValorCentavos int64  `json:"valor_centavos"`
	Tipo          string `json:"tipo"`
	CategoriaID   *int64 `json:"categoria_id"`
	Conta         string `json:"conta"`
	Pessoa        string `json:"pessoa"`
	Fonte         string `json:"fonte"`
	Natureza      string `json:"natureza"` // "", "pagamento" ou "estorno"
}

func paraDTO(poTran financas.Transacao) transacaoDTO {
	return transacaoDTO{
		ID:            poTran.ID,
		Data:          util.FormISO(poTran.Data),
		Descricao:     poTran.Descricao,
		ValorCentavos: int64(poTran.Valor),
		Tipo:          string(poTran.Tipo),
		CategoriaID:   poTran.CategoriaID,
		Conta:         poTran.Conta,
		Pessoa:        poTran.Pessoa,
		Fonte:         poTran.Fonte,
		Natureza:      poTran.Natureza,
	}
}

func (s *Servidor) listarTransacoes(w http.ResponseWriter, r *http.Request) {
	loFilt, err := filtroDaURL(r)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	laTran, err := s.dados(r).Listar(r.Context(), loFilt)
	if err != nil {
		erroInterno(w, err)
		return
	}

	lnTota, err := s.dados(r).Contar(r.Context(), loFilt)
	if err != nil {
		erroInterno(w, err)
		return
	}

	laDTO := make([]transacaoDTO, 0, len(laTran))
	for _, loTran := range laTran {
		laDTO = append(laDTO, paraDTO(loTran))
	}

	responderJSON(w, http.StatusOK, map[string]any{
		"transacoes": laDTO,
		"total":      lnTota,
	})
}

func filtroDaURL(r *http.Request) (financas.Filtro, error) {
	loQuer := r.URL.Query()
	loFilt := financas.Filtro{
		Pessoa: loQuer.Get("pessoa"),
		Conta:  loQuer.Get("conta"),
		Tipo:   financas.Tipo(loQuer.Get("tipo")),
		Busca:  loQuer.Get("busca"),
	}

	if lcDe := loQuer.Get("de"); lcDe != "" {
		ldDe, err := util.ParsData(lcDe)
		if err != nil {
			return loFilt, err
		}
		loFilt.De = ldDe
	}

	if lcAte := loQuer.Get("ate"); lcAte != "" {
		ldAte, err := util.ParsData(lcAte)
		if err != nil {
			return loFilt, err
		}
		loFilt.Ate = ldAte
	}

	if lcCate := loQuer.Get("categoria"); lcCate != "" {
		lnCate, err := strconv.ParseInt(lcCate, 10, 64)
		if err != nil {
			return loFilt, err
		}
		loFilt.CategoriaID = &lnCate
	}
	// "Sem categoria" nao tem id: o clique nela no dashboard vem como sem_categoria=1
	if loQuer.Get("sem_categoria") == "1" {
		loFilt.SemCategoria = true
	}

	loFilt.Limite, _ = strconv.Atoi(loQuer.Get("limite"))
	loFilt.Offset, _ = strconv.Atoi(loQuer.Get("offset"))
	return loFilt, nil
}

// entradaTransacao e o corpo aceito no POST. Usado pelo lancamento manual e pelo n8n.
type entradaTransacao struct {
	Data          string `json:"data"`
	Descricao     string `json:"descricao"`
	ValorCentavos *int64 `json:"valor_centavos"`
	Valor         string `json:"valor"` // alternativa em texto: "R$ 45,90"
	Tipo          string `json:"tipo"`
	CategoriaID   *int64 `json:"categoria_id"`
	Conta         string `json:"conta"`
	Pessoa        string `json:"pessoa"`
	Fonte         string `json:"fonte"`
}

func (s *Servidor) criarTransacao(w http.ResponseWriter, r *http.Request) {
	var loEntr entradaTransacao
	if err := json.NewDecoder(r.Body).Decode(&loEntr); err != nil {
		erroJSON(w, http.StatusBadRequest, "json invalido: "+err.Error())
		return
	}

	ldData := time.Now()
	if loEntr.Data != "" {
		var err error
		if ldData, err = util.ParsData(loEntr.Data); err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	// aceita valor_centavos (inteiro) ou valor (texto), nessa ordem
	var lnValo int64
	switch {
	case loEntr.ValorCentavos != nil:
		lnValo = *loEntr.ValorCentavos
	case loEntr.Valor != "":
		var err error
		if lnValo, err = util.ParsValo(loEntr.Valor); err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
	default:
		erroJSON(w, http.StatusBadRequest, "informe valor_centavos ou valor")
		return
	}

	// So da para deduzir o tipo quando o valor veio negativo — ai e saida, sem duvida.
	// Valor positivo sem tipo e ambiguo: "18,50" tanto pode ser uma compra quanto um
	// recebimento. Chutar errado inflaciona ou desconta o saldo em silencio, entao exige.
	loTipo := financas.Tipo(loEntr.Tipo)
	if loTipo == "" {
		if lnValo >= 0 {
			erroJSON(w, http.StatusBadRequest,
				`informe "tipo" ("debito" ou "credito"): valor positivo sem tipo e ambiguo`)
			return
		}
		loTipo = financas.Debito
	}
	if !loTipo.Valido() {
		erroJSON(w, http.StatusBadRequest, `tipo deve ser "debito" ou "credito"`)
		return
	}

	// debito e sempre negativo no banco, credito sempre positivo
	if loTipo == financas.Debito && lnValo > 0 {
		lnValo = -lnValo
	}
	if loTipo == financas.Credito && lnValo < 0 {
		lnValo = -lnValo
	}

	lcFont := loEntr.Fonte
	if lcFont == "" {
		lcFont = "manual"
	}

	loTran := financas.Transacao{
		Data:        ldData,
		Descricao:   loEntr.Descricao,
		Valor:       financas.Centavos(lnValo),
		Tipo:        loTipo,
		CategoriaID: loEntr.CategoriaID,
		Conta:       loEntr.Conta,
		Pessoa:      loEntr.Pessoa,
		Fonte:       lcFont,
	}

	if err := loTran.Validar(); err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	loTran.Natureza = financas.NaturezaDe(loTran.Descricao, loTran.Tipo, false)

	// sem categoria explicita, tenta as regras e as lojas conhecidas
	if loTran.CategoriaID == nil {
		laRegr, err := s.dados(r).ListarRegras(r.Context())
		if err == nil {
			laCate, _ := s.dados(r).ListarCategorias(r.Context())
			loTran.CategoriaID = importador.NovoCategorizador(laRegr).ComCategorias(laCate).Classificar(loTran.Descricao)
		}
	}

	// pessoa digitando: lancamento identico a outro e um segundo gasto e entra. Automacao (n8n):
	// identico e a mesma chamada repetida, e recusar deixa o reenvio sem efeito colateral.
	inserir := s.dados(r).InserirRepetindo
	if strings.HasPrefix(r.URL.Path, "/api/integracao/") {
		inserir = s.dados(r).Inserir
	}
	err := inserir(r.Context(), &loTran)
	switch {
	case errors.Is(err, armazenamento.ErrTransacaoRepetida):
		erroJSON(w, http.StatusConflict, "já existe um lançamento com a mesma data, descrição e valor")
		return
	case errors.Is(err, armazenamento.ErrCategoriaAlheia):
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		erroInterno(w, err)
		return
	}

	responderJSON(w, http.StatusCreated, paraDTO(loTran))
}

func (s *Servidor) categorizarTransacao(w http.ResponseWriter, r *http.Request) {
	lnTran, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "id invalido")
		return
	}

	var loCorp struct {
		CategoriaID *int64 `json:"categoria_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&loCorp); err != nil {
		erroJSON(w, http.StatusBadRequest, "json invalido")
		return
	}

	if err := s.dados(r).Categorizar(r.Context(), lnTran, loCorp.CategoriaID); err != nil {
		erroInterno(w, err)
		return
	}

	responderJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
