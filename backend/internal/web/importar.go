package web

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/importador"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/util"
)

// limite do upload: extrato de banco nao passa disso nem de longe,
// e sem teto qualquer upload grande derruba o servidor por memoria
const tamanhoMaximoUpload = 8 << 20 // 8 MB

func (s *Servidor) importar(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, tamanhoMaximoUpload)

	if err := r.ParseMultipartForm(tamanhoMaximoUpload); err != nil {
		erroJSON(w, http.StatusBadRequest, "upload invalido ou maior que 8 MB: "+err.Error())
		return
	}

	loArqu, loCabe, err := r.FormFile("arquivo")
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "envie o arquivo no campo 'arquivo'")
		return
	}
	defer loArqu.Close()

	laDado, err := io.ReadAll(loArqu)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "erro ao ler o arquivo: "+err.Error())
		return
	}

	loFont := importador.NovoArquivo(
		loCabe.Filename,
		laDado,
		r.FormValue("conta"),
		r.FormValue("pessoa"),
		importador.TipoArquivo(r.FormValue("tipo")),
	)

	// mes da fatura: o que o usuario escolheu na tela; senao, o do nome do arquivo do Nubank
	ldMesF, llTemM := importador.MesDoArquivo(loCabe.Filename)
	if lcMesF := r.FormValue("mes_fatura"); lcMesF != "" {
		ldEsco, err := time.ParseInLocation("2006-01", lcMesF, time.Local)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "mes_fatura fora do formato AAAA-MM")
			return
		}
		ldMesF, llTemM = ldEsco, true
	}
	if llTemM {
		loFont.ComMesFatura(ldMesF)
	}
	lcMesF := ""
	if llTemM {
		lcMesF = ldMesF.Format("2006-01")
	}

	laTran, err := loFont.Importar(r.Context())
	if err != nil {
		erroJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	// categoriza antes de gravar, para nao precisar de segundo passe: primeiro a parcela nova de
	// compra que ja existe (herda a categoria da compra), depois regras e lojas conhecidas
	lnCateg, err := s.categorizarImportadas(r, laTran)
	if err != nil {
		erroInterno(w, err)
		return
	}

	// fatura de cartao com mes conhecido: o arquivo passa a ser a fatura do mes (concilia com o que
	// ja estava). Reimportar a fatura aberta nao duplica mais as parcelas.
	var loConc *financas.Conciliacao
	if loFont.Detectado == importador.Cartao && llTemM {
		laExis, err := s.dadosFatura(r).Listar(r.Context(),
			financas.Filtro{De: ldMesF, Ate: ldMesF.AddDate(0, 1, -1), SemLimite: true})
		if err != nil {
			erroInterno(w, err)
			return
		}
		loCalc := financas.ConciliarFatura(laTran, laExis, loFont.Conta())
		loConc = &loCalc
	}

	// prever=1 devolve o que ACONTECERIA sem gravar nada — usado na tela de conferencia
	if r.FormValue("prever") == "1" {
		laPrev := make([]transacaoDTO, 0, len(laTran))
		for _, loTran := range laTran {
			laPrev = append(laPrev, paraDTO(loTran))
		}
		loResp := map[string]any{
			"previa":        true,
			"arquivo":       loCabe.Filename,
			"formato":       string(loFont.Formato),
			"banco":         loFont.Banco,
			"layout":        loFont.Layout,
			"conta":         loFont.Conta(),
			"tipo":          string(loFont.Detectado),
			"mes_fatura":    lcMesF,
			"total_linhas":  loFont.Linhas,
			"validas":       len(laTran),
			"com_erro":      len(loFont.Erros),
			"categorizadas": lnCateg,
			"erros":         loFont.Erros,
			"transacoes":    laPrev,
		}
		if loConc != nil {
			laSobr := make([]transacaoDTO, 0, len(loConc.Sobram))
			for _, loTran := range loConc.Sobram {
				laSobr = append(laSobr, paraDTO(loTran))
			}
			loResp["conciliacao"] = map[string]any{
				"iguais": len(loConc.Iguais), "novas": len(loConc.Novas), "sobram": laSobr,
			}
		}
		responderJSON(w, http.StatusOK, loResp)
		return
	}

	var lnInse, lnDupl, lnRemo int
	if loConc != nil {
		lnInse, err = s.dadosFatura(r).AplicarConciliacao(r.Context(), *loConc)
		lnDupl, lnRemo = len(loConc.Iguais), len(loConc.Sobram)
	} else {
		lnInse, lnDupl, err = s.dados(r).InserirLote(r.Context(), laTran)
	}
	if err != nil {
		erroInterno(w, err)
		return
	}

	loImpo := financas.Importacao{
		Arquivo:     loCabe.Filename,
		Fonte:       string(loFont.Formato),
		Conta:       loFont.Conta(),
		TotalLinhas: loFont.Linhas,
		Importadas:  lnInse,
		Duplicadas:  lnDupl,
		ComErro:     len(loFont.Erros),
	}
	if err := s.dados(r).RegistrarImportacao(r.Context(), &loImpo); err != nil {
		// a importacao ja gravou; falhar o registro de auditoria nao deve desfazer nada
		erroJSON(w, http.StatusOK, "importado, mas o registro de auditoria falhou: "+err.Error())
		return
	}

	loResp := map[string]any{
		"id":            loImpo.ID,
		"arquivo":       loImpo.Arquivo,
		"formato":       string(loFont.Formato),
		"banco":         loFont.Banco,
		"layout":        loFont.Layout,
		"conta":         loImpo.Conta,
		"tipo":          string(loFont.Detectado),
		"mes_fatura":    lcMesF,
		"total_linhas":  loFont.Linhas,
		"importadas":    lnInse,
		"duplicadas":    lnDupl,
		"com_erro":      len(loFont.Erros),
		"categorizadas": lnCateg,
		"erros":         loFont.Erros,
	}
	if loConc != nil {
		loResp["removidas"] = lnRemo // so na fatura conciliada: a tela mostra o que entrou e saiu
	}
	responderJSON(w, http.StatusOK, loResp)
}

func (s *Servidor) listarImportacoes(w http.ResponseWriter, r *http.Request) {
	lnLimi, _ := strconv.Atoi(r.URL.Query().Get("limite"))

	laImpo, err := s.dados(r).ListarImportacoes(r.Context(), lnLimi)
	if err != nil {
		erroInterno(w, err)
		return
	}

	laDTO := make([]map[string]any, 0, len(laImpo))
	for _, loImpo := range laImpo {
		laDTO = append(laDTO, map[string]any{
			"id":           loImpo.ID,
			"arquivo":      loImpo.Arquivo,
			"fonte":        loImpo.Fonte,
			"conta":        loImpo.Conta,
			"total_linhas": loImpo.TotalLinhas,
			"importadas":   loImpo.Importadas,
			"duplicadas":   loImpo.Duplicadas,
			"com_erro":     loImpo.ComErro,
			"criado_em":    util.FormDtHr(loImpo.CriadoEm),
		})
	}

	responderJSON(w, http.StatusOK, map[string]any{"importacoes": laDTO})
}

func (s *Servidor) categorizarImportadas(r *http.Request, paTran []financas.Transacao) (int, error) {
	ctx := r.Context()
	loDado := s.dados(r)
	laExis, err := loDado.Listar(ctx, financas.Filtro{Tipo: financas.Debito, Parceladas: true, SemLimite: true})
	if err != nil {
		return 0, err
	}
	lnCate := financas.HerdarCategoria(paTran, laExis)

	laRegr, err := loDado.ListarRegras(ctx)
	if err != nil {
		return 0, err
	}
	laCate, err := loDado.ListarCategorias(ctx)
	if err != nil {
		return 0, err
	}
	lnCate += importador.NovoCategorizador(laRegr).ComCategorias(laCate).AplicarEm(paTran)

	// estorno entra na categoria da compra devolvida, para abater o gasto no lugar certo
	loPorL := map[string]*int64{}
	for _, loTran := range append(laExis, paTran...) {
		if loTran.Tipo == financas.Debito && loTran.CategoriaID != nil {
			loPorL[financas.NomeEstabelecimento(loTran.Descricao)] = loTran.CategoriaID
		}
	}
	for i := range paTran {
		if paTran[i].Natureza != financas.NatEstorno || paTran[i].CategoriaID != nil {
			continue
		}
		lcLoja := financas.LojaDoEstorno(paTran[i].Descricao)
		if _, llTem := loPorL[lcLoja]; !llTem && len(lcLoja) >= 3 {
			// a compra pode ser de uma fatura anterior e a vista (fora da lista de parceladas)
			laAcha, err := loDado.Listar(ctx, financas.Filtro{Tipo: financas.Debito, Busca: lcLoja, Limite: 20})
			if err != nil {
				return 0, err
			}
			for _, loAcha := range laAcha {
				if loAcha.CategoriaID != nil && financas.NomeEstabelecimento(loAcha.Descricao) == lcLoja {
					loPorL[lcLoja] = loAcha.CategoriaID
					break
				}
			}
		}
		if loCate := loPorL[lcLoja]; loCate != nil {
			paTran[i].CategoriaID = loCate
			lnCate++
		}
	}
	return lnCate, nil
}
