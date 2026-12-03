package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/armazenamento"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// exportarConta e a portabilidade da LGPD (art. 18, II e V): um arquivo so, em formato aberto,
// com tudo o que o sistema guarda da familia de quem pediu. Nada alem disso existe no banco.
func (s *Servidor) exportarConta(w http.ResponseWriter, r *http.Request) {
	loUsua := usuarioDe(r)
	lcUsua := strconv.FormatInt(loUsua.ID, 10)
	// a exportacao le a base inteira da familia: sem teto, um laco de pedidos pesaria no banco
	if s.limExpo.bloqueado(lcUsua) {
		erroJSON(w, http.StatusTooManyRequests, "muitas exportações seguidas, tente mais tarde")
		return
	}
	s.limExpo.registrar(lcUsua)

	ctx := r.Context()
	loDado := s.dadosFatura(r) // sem a visao da tela: sai tudo, com a data e o mes da fatura de cada linha

	laCate, err := loDado.ListarCategorias(ctx)
	if err != nil {
		erroInterno(w, err)
		return
	}
	laRegr, err := loDado.ListarRegras(ctx)
	if err != nil {
		erroInterno(w, err)
		return
	}
	laTran, err := loDado.Listar(ctx, financas.Filtro{SemLimite: true})
	if err != nil {
		erroInterno(w, err)
		return
	}
	laAtiv, err := loDado.ListarAtivos(ctx)
	if err != nil {
		erroInterno(w, err)
		return
	}
	laMemb, err := s.auth.Membros(ctx, loUsua.FamiliaID)
	if err != nil {
		erroInterno(w, err)
		return
	}
	loInic, err := loDado.SaldosIniciais(ctx)
	if err != nil {
		erroInterno(w, err)
		return
	}
	laAjuDTO := make([]map[string]any, 0, len(loInic))
	for lcCont, lnSald := range loInic {
		laAjuDTO = append(laAjuDTO, map[string]any{"cartao": lcCont, "saldo_inicial_centavos": int64(lnSald)})
	}

	loNome := map[int64]string{}
	laCatDTO := make([]map[string]any, 0, len(laCate))
	for _, loCate := range laCate {
		loNome[loCate.ID] = loCate.Nome
		loDTO := map[string]any{"nome": loCate.Nome, "orcamento_centavos": nil}
		if loCate.Orcamento != nil {
			loDTO["orcamento_centavos"] = int64(*loCate.Orcamento)
		}
		laCatDTO = append(laCatDTO, loDTO)
	}
	laRegDTO := make([]map[string]any, 0, len(laRegr))
	for _, loRegr := range laRegr {
		laRegDTO = append(laRegDTO, map[string]any{"padrao": loRegr.Padrao, "categoria": loNome[loRegr.CategoriaID]})
	}
	laTraDTO := make([]map[string]any, 0, len(laTran))
	for _, loTran := range laTran {
		lcCate := ""
		if loTran.CategoriaID != nil {
			lcCate = loNome[*loTran.CategoriaID]
		}
		laTraDTO = append(laTraDTO, map[string]any{
			"data": util.FormISO(loTran.Data), "mes_fatura": loTran.Referencia().Format("2006-01"),
			"descricao": loTran.Descricao, "valor_centavos": int64(loTran.Valor), "tipo": string(loTran.Tipo),
			"natureza": loTran.Natureza, "categoria": lcCate, "conta": loTran.Conta, "pessoa": loTran.Pessoa,
			"fonte": loTran.Fonte,
		})
	}
	laAtiDTO := make([]map[string]any, 0, len(laAtiv))
	for _, loAtiv := range laAtiv {
		laAtiDTO = append(laAtiDTO, map[string]any{
			"nome": loAtiv.Nome, "tipo": loAtiv.Tipo, "moeda": loAtiv.Moeda, "saldo_centavos": int64(loAtiv.Saldo),
			"meta_centavos": int64(loAtiv.Meta), "atualizado_em": util.FormDtHr(loAtiv.AtualizadoEm),
		})
	}
	laMemDTO := make([]map[string]string, 0, len(laMemb))
	for _, loMemb := range laMemb {
		laMemDTO = append(laMemDTO, map[string]string{"nome": loMemb.Nome, "email": loMemb.Email})
	}

	loCorp := map[string]any{
		"gerado_em": time.Now().Format(time.RFC3339),
		"aviso":     "Valores em centavos (R$ 12,34 = 1234). Saída é negativa, entrada é positiva.",
		"usuario": map[string]any{
			"nome": loUsua.Nome, "email": loUsua.Email, "consentiu_em": dataHoraOuNulo(loUsua.ConsentiuEm),
		},
		"familia":       map[string]any{"nome": loUsua.FamiliaNome, "membros": laMemDTO},
		"categorias":    laCatDTO,
		"regras":        laRegDTO,
		"transacoes":    laTraDTO,
		"investimentos": laAtiDTO,
		// o que a pessoa informou para a fatura do site bater com a do app do banco
		"ajustes_de_fatura": laAjuDTO,
	}

	laJSON, err := json.MarshalIndent(loCorp, "", "  ")
	if err != nil {
		erroInterno(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`attachment; filename="jarvis-meus-dados-%s.json"`, time.Now().Format("2006-01-02")))
	w.Header().Set("Cache-Control", "no-store") // dado pessoal: nao fica no cache do navegador nem de proxy
	w.Write(laJSON)
}

func dataHoraOuNulo(pdData *time.Time) any {
	if pdData == nil {
		return nil
	}
	return pdData.Format(time.RFC3339)
}

// apagarConta revoga o consentimento: some o usuario e, se ele era o ultimo da familia, todos os
// dados dela. Nao tem volta, entao exige a senha de novo (sessao aberta num computador
// compartilhado nao basta); conta criada pelo Google confirma digitando o proprio e-mail.
func (s *Servidor) apagarConta(w http.ResponseWriter, r *http.Request) {
	loUsua := usuarioDe(r)
	// a conta do dono e a familia 1, com os dados de antes do login e o painel: so sai pelo banco
	if s.ehAdmin(loUsua) {
		erroJSON(w, http.StatusForbidden, "a conta do administrador não pode ser apagada por aqui")
		return
	}
	if s.limLogi.bloqueado(ipDe(r)) || s.limMail.bloqueado(loUsua.Email) {
		erroJSON(w, http.StatusTooManyRequests, "muitas tentativas, espere alguns minutos")
		return
	}

	var loCorp struct {
		Senha       string `json:"senha"`
		Confirmacao string `json:"confirmacao"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&loCorp); err != nil {
		erroJSON(w, http.StatusBadRequest, "json invalido")
		return
	}

	_, lcHash, err := s.auth.SenhaDoEmail(r.Context(), loUsua.Email)
	if err != nil && !errors.Is(err, armazenamento.ErrNaoEncontrado) {
		erroInterno(w, err)
		return
	}
	if lcHash != "" {
		errSenh := comBcrypt(func() error { return bcrypt.CompareHashAndPassword([]byte(lcHash), []byte(loCorp.Senha)) })
		if errSenh != nil {
			s.limLogi.registrar(ipDe(r))
			s.limMail.registrar(loUsua.Email)
			erroJSON(w, http.StatusUnauthorized, "senha incorreta")
			return
		}
	} else if !strings.EqualFold(strings.TrimSpace(loCorp.Confirmacao), loUsua.Email) || loUsua.Email == "" {
		erroJSON(w, http.StatusBadRequest, "digite o e-mail da conta para confirmar")
		return
	}

	llFami, err := s.auth.ApagarConta(r.Context(), loUsua.ID)
	if err != nil {
		erroInterno(w, err)
		return
	}
	// so o id no log: o e-mail de quem pediu para sair nao fica guardado em lugar nenhum
	log.Printf("conta apagada: usuario %d, familia %d apagada junto: %v", loUsua.ID, loUsua.FamiliaID, llFami)

	http.SetCookie(w, &http.Cookie{Name: cCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
		Secure: s.https(r), SameSite: http.SameSiteLaxMode})
	responderJSON(w, http.StatusOK, map[string]bool{"ok": true, "familia_apagada": llFami})
}
