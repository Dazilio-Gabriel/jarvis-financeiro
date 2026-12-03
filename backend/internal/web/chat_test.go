package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/armazenamento"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/assistente"
)

type assistenteFalso struct {
	resp  assistente.Resposta
	err   error
	pergu string
	hist  []assistente.Turno
	fonte assistente.Fonte
}

func (a *assistenteFalso) Perguntar(_ context.Context, paHist []assistente.Turno, pcPerg string) (assistente.Resposta, error) {
	a.pergu, a.hist = pcPerg, paHist
	return a.resp, a.err
}

// authFalso: o token "tok-<id>" e a sessao do usuario <id>, da familia 10*<id>
type authFalso struct {
	usuarios map[string]armazenamento.Usuario // por e-mail
	senhas   map[string]string
	sessoes  map[string]armazenamento.Usuario
	dono     bool // o ultimo cadastro podia assumir a familia 1?
	google   string
	usoIA    int
	redef    map[string]redefFalsa // hash do token de nova senha
	apagados []int64               // contas apagadas pela propria pessoa
}

type redefFalsa struct {
	usuario int64
	expira  time.Time
}

func novoAuthFalso() *authFalso {
	return &authFalso{usuarios: map[string]armazenamento.Usuario{}, senhas: map[string]string{},
		redef:   map[string]redefFalsa{},
		sessoes: map[string]armazenamento.Usuario{hashToken("tok-1"): {ID: 1, FamiliaID: 10, Nome: "Ana"}}}
}

func (a *authFalso) FamiliaDoConvite(_ context.Context, pcConv string) (string, error) {
	if pcConv == "CONVITE123" {
		return "Família da Ana", nil
	}
	return "", armazenamento.ErrConviteInvalido
}

func (a *authFalso) EntrarComGoogle(_ context.Context, pcGoog, pcMail, pcNome, pcConv string, llDono, llCria bool) (armazenamento.Usuario, error) {
	a.dono = llDono
	if pcConv != "" && pcConv != "CONVITE123" {
		return armazenamento.Usuario{}, armazenamento.ErrConviteInvalido
	}
	if loUsua, llExis := a.usuarios[pcMail]; llExis {
		return loUsua, nil
	}
	if !llCria {
		return armazenamento.Usuario{}, armazenamento.ErrSemAceite
	}
	loUsua := armazenamento.Usuario{ID: int64(len(a.usuarios) + 2), FamiliaID: 30, Nome: pcNome, Email: pcMail}
	a.usuarios[pcMail] = loUsua
	a.google = pcGoog
	return loUsua, nil
}

func (a *authFalso) RegistrarUsoIA(_ context.Context, pnUsua int64, pnToke int) error {
	a.usoIA += pnToke
	return nil
}

func (a *authFalso) PainelAdmin(context.Context) (armazenamento.Painel, error) {
	return armazenamento.Painel{Usuarios: 7}, nil
}

func (a *authFalso) NovoConvite(context.Context, int64) (string, error) {
	return "NOVO123456", nil
}

func (a *authFalso) Cadastrar(_ context.Context, pcNome, pcMail, pcHash, pcConv string, llDono bool) (armazenamento.Usuario, error) {
	a.dono = llDono
	if _, llExis := a.usuarios[pcMail]; llExis {
		return armazenamento.Usuario{}, armazenamento.ErrEmailEmUso
	}
	if pcConv != "" && pcConv != "CONVITE123" {
		return armazenamento.Usuario{}, armazenamento.ErrConviteInvalido
	}
	loUsua := armazenamento.Usuario{ID: int64(len(a.usuarios) + 2), FamiliaID: 20, Nome: pcNome, Email: pcMail}
	a.usuarios[pcMail], a.senhas[pcMail] = loUsua, pcHash
	return loUsua, nil
}

func (a *authFalso) SenhaDoEmail(_ context.Context, pcMail string) (armazenamento.Usuario, string, error) {
	loUsua, llExis := a.usuarios[pcMail]
	if !llExis {
		return armazenamento.Usuario{}, "", armazenamento.ErrNaoEncontrado
	}
	return loUsua, a.senhas[pcMail], nil
}

func (a *authFalso) CriarSessao(_ context.Context, pnUsua int64, pcHash string, _ time.Time) error {
	for _, loUsua := range a.usuarios {
		if loUsua.ID == pnUsua {
			a.sessoes[pcHash] = loUsua
		}
	}
	return nil
}

func (a *authFalso) Sessao(_ context.Context, pcHash string) (armazenamento.Usuario, error) {
	if loUsua, llExis := a.sessoes[pcHash]; llExis {
		return loUsua, nil
	}
	return armazenamento.Usuario{}, armazenamento.ErrSessaoExpirada
}

func (a *authFalso) ApagarSessao(_ context.Context, pcHash string) error {
	delete(a.sessoes, pcHash)
	return nil
}

func (a *authFalso) CriarRedefinicao(_ context.Context, pnUsua int64, pcHash string, pdExpi time.Time) error {
	for lcHash, loRede := range a.redef {
		if loRede.usuario == pnUsua {
			delete(a.redef, lcHash) // como no banco: so o ultimo link vale
		}
	}
	a.redef[pcHash] = redefFalsa{pnUsua, pdExpi}
	return nil
}

func (a *authFalso) RedefinirSenha(_ context.Context, pcHash, pcSenh string) (armazenamento.Usuario, error) {
	loRede, llExis := a.redef[pcHash]
	if !llExis || time.Now().After(loRede.expira) {
		return armazenamento.Usuario{}, armazenamento.ErrLinkInvalido
	}
	delete(a.redef, pcHash)
	for lcHash, loUsua := range a.sessoes {
		if loUsua.ID == loRede.usuario {
			delete(a.sessoes, lcHash)
		}
	}
	for lcMail, loUsua := range a.usuarios {
		if loUsua.ID == loRede.usuario {
			a.senhas[lcMail] = pcSenh
			return loUsua, nil
		}
	}
	return armazenamento.Usuario{}, armazenamento.ErrNaoEncontrado
}

func (a *authFalso) Membros(context.Context, int64) ([]armazenamento.Usuario, error) {
	return nil, nil
}

// ApagarConta tira o usuario e as sessoes dele; a familia "some" quando ele era o unico nela
func (a *authFalso) ApagarConta(_ context.Context, pnUsua int64) (bool, error) {
	llSozi := true
	for lcMail, loUsua := range a.usuarios {
		if loUsua.ID == pnUsua {
			delete(a.usuarios, lcMail)
			delete(a.senhas, lcMail)
			a.apagados = append(a.apagados, pnUsua)
		}
	}
	for lcHash, loUsua := range a.sessoes {
		if loUsua.ID == pnUsua {
			delete(a.sessoes, lcHash)
		}
	}
	return llSozi, nil
}

// servidorTeste: MySQL vazio (sem conexao) basta, porque os handlers testados aqui so
// montam o escopo da familia e nao chegam a consultar o banco
func servidorTeste(poFals *assistenteFalso) (*Servidor, *authFalso) {
	loAuth := novoAuthFalso()
	loServ := NovoServidor(&armazenamento.MySQL{}, "")
	loServ.auth = loAuth
	if poFals != nil {
		loServ.ComAssistente(func(poFont assistente.Fonte) Perguntador {
			poFals.fonte = poFont
			return poFals
		})
	}
	return loServ, loAuth
}

func pedir(poServ *Servidor, pcMeto, pcRota, pcCorp, pcToke string) *httptest.ResponseRecorder {
	loReq := httptest.NewRequest(pcMeto, pcRota, strings.NewReader(pcCorp))
	if pcToke != "" {
		loReq.AddCookie(&http.Cookie{Name: cCookie, Value: pcToke})
	}
	loRec := httptest.NewRecorder()
	poServ.Rotas().ServeHTTP(loRec, loReq)
	return loRec
}

func TestRotaProtegidaSemLoginDevolve401(t *testing.T) {
	loServ, _ := servidorTeste(&assistenteFalso{})
	// rota nova fora da lista de prefixos protegidos do Rotas() da 404 mesmo logado: toda rota entra aqui
	for _, lcRota := range []string{"/api/chat", "/api/transacoes", "/api/estatisticas", "/api/auth/eu",
		"/api/parcelas", "PUT /api/parcelas/1/categoria", "DELETE /api/parcelas/1/repetidas", "/api/fatura",
		"/api/alertas", "/api/conta/exportar", "DELETE /api/conta", "PUT /api/fatura", "POST /api/categorias/cores"} {
		lcMeto := http.MethodGet
		if lcRota == "/api/chat" {
			lcMeto = http.MethodPost
		}
		if lcAnte, lcDepo, llTem := strings.Cut(lcRota, " "); llTem {
			lcMeto, lcRota = lcAnte, lcDepo
		}
		if loRec := pedir(loServ, lcMeto, lcRota, `{}`, ""); loRec.Code != http.StatusUnauthorized {
			t.Errorf("%s sem login: status %d", lcRota, loRec.Code)
		}
		if loRec := pedir(loServ, lcMeto, lcRota, `{}`, "token-inventado"); loRec.Code != http.StatusUnauthorized {
			t.Errorf("%s com token falso: status %d", lcRota, loRec.Code)
		}
	}
}

func TestChatSemAssistenteDevolve503(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	if loRec := pedir(loServ, http.MethodPost, "/api/chat", `{"pergunta":"oi"}`, "tok-1"); loRec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d", loRec.Code)
	}
}

func TestChatValidaEntrada(t *testing.T) {
	loServ, _ := servidorTeste(&assistenteFalso{})
	casos := map[string]string{
		"json quebrado":  `{"pergunta":`,
		"pergunta vazia": `{"pergunta":"   "}`,
		"muito longa":    `{"pergunta":"` + strings.Repeat("a", nMaxPergunta+1) + `"}`,
	}
	for lcNome, lcCorp := range casos {
		t.Run(lcNome, func(t *testing.T) {
			if loRec := pedir(loServ, http.MethodPost, "/api/chat", lcCorp, "tok-1"); loRec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, esperado 400", loRec.Code)
			}
		})
	}
}

func TestChatRespondeComDadosDaFamiliaLogada(t *testing.T) {
	loFals := &assistenteFalso{resp: assistente.Resposta{
		Texto: "Você gastou R$ 10,00.", Ferramentas: []string{"resumo_periodo"}, Tokens: 300,
	}}
	loServ, _ := servidorTeste(loFals)

	loRec := pedir(loServ, http.MethodPost, "/api/chat",
		`{"pergunta":" quanto gastei? ","historico":[{"papel":"usuario","conteudo":"oi"}]}`, "tok-1")
	if loRec.Code != http.StatusOK {
		t.Fatalf("status = %d, corpo %s", loRec.Code, loRec.Body)
	}

	var loCorp struct {
		Resposta    string   `json:"resposta"`
		Ferramentas []string `json:"ferramentas"`
		Tokens      int      `json:"tokens"`
	}
	if err := json.NewDecoder(loRec.Body).Decode(&loCorp); err != nil {
		t.Fatal(err)
	}
	if loCorp.Resposta != "Você gastou R$ 10,00." || loCorp.Tokens != 300 || len(loCorp.Ferramentas) != 1 {
		t.Errorf("corpo = %+v", loCorp)
	}
	if loFals.pergu != "quanto gastei?" || len(loFals.hist) != 1 {
		t.Errorf("repassou pergunta %q e historico %v", loFals.pergu, loFals.hist)
	}

	// o ponto de seguranca: as ferramentas do chat leem so a familia da sessao (Ana = familia 10)
	loFami, llOk := loFals.fonte.(*armazenamento.Familia)
	if !llOk || loFami.ID() != 10 {
		t.Errorf("assistente recebeu %#v; esperado o repositorio da familia 10", loFals.fonte)
	}
}

func TestChatErroDoModeloViraBadGateway(t *testing.T) {
	loServ, _ := servidorTeste(&assistenteFalso{err: errors.New("groq 429")})
	loRec := pedir(loServ, http.MethodPost, "/api/chat", `{"pergunta":"oi"}`, "tok-1")
	if loRec.Code != http.StatusBadGateway {
		t.Errorf("status = %d", loRec.Code)
	}
	if strings.Contains(loRec.Body.String(), "429") {
		t.Errorf("detalhe interno vazou para o cliente: %s", loRec.Body)
	}
}

func TestCadastroLoginSair(t *testing.T) {
	loServ, loAuth := servidorTeste(nil)

	casos := map[string]string{
		"sem nome":       `{"nome":"","email":"a@b.com","senha":"12345678","aceite":true}`,
		"email invalido": `{"nome":"Ana","email":"nao-e-email","senha":"12345678","aceite":true}`,
		"senha curta":    `{"nome":"Ana","email":"a@b.com","senha":"123","aceite":true}`,
		"sem aceite":     `{"nome":"Ana","email":"a@b.com","senha":"12345678"}`,
		"aceite falso":   `{"nome":"Ana","email":"a@b.com","senha":"12345678","aceite":false}`,
		"convite errado": `{"nome":"Ana","email":"a@b.com","senha":"12345678","aceite":true,"convite":"XXX"}`,
	}
	for lcNome, lcCorp := range casos {
		if loRec := pedir(loServ, http.MethodPost, "/api/auth/cadastro", lcCorp, ""); loRec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", lcNome, loRec.Code)
		}
	}

	loRec := pedir(loServ, http.MethodPost, "/api/auth/cadastro",
		`{"nome":"Bia","email":" Bia@Exemplo.com ","senha":"senha-forte-1","aceite":true}`, "")
	if loRec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", loRec.Code, loRec.Body)
	}
	if bcrypt.CompareHashAndPassword([]byte(loAuth.senhas["bia@exemplo.com"]), []byte("senha-forte-1")) != nil {
		t.Error("senha nao foi gravada como bcrypt (ou e-mail nao foi normalizado)")
	}
	loCook := loRec.Result().Cookies()
	if len(loCook) != 1 || !loCook[0].HttpOnly || loCook[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie de sessao = %+v", loCook)
	}

	if loRec := pedir(loServ, http.MethodPost, "/api/auth/cadastro",
		`{"nome":"Bia","email":"bia@exemplo.com","senha":"outra-senha","aceite":true}`, ""); loRec.Code != http.StatusConflict {
		t.Errorf("e-mail repetido: status %d", loRec.Code)
	}

	// a sessao do cadastro ja vale
	if loRec := pedir(loServ, http.MethodGet, "/api/auth/eu", "", loCook[0].Value); loRec.Code != http.StatusOK {
		t.Errorf("eu com sessao do cadastro: %d", loRec.Code)
	}

	if loRec := pedir(loServ, http.MethodPost, "/api/auth/login",
		`{"email":"bia@exemplo.com","senha":"errada-123"}`, ""); loRec.Code != http.StatusUnauthorized {
		t.Errorf("senha errada: status %d", loRec.Code)
	}
	if loRec := pedir(loServ, http.MethodPost, "/api/auth/login",
		`{"email":"ninguem@exemplo.com","senha":"qualquer-1"}`, ""); loRec.Code != http.StatusUnauthorized {
		t.Errorf("e-mail inexistente: status %d", loRec.Code)
	}
	loRec = pedir(loServ, http.MethodPost, "/api/auth/login", `{"email":"BIA@exemplo.com","senha":"senha-forte-1"}`, "")
	if loRec.Code != http.StatusOK {
		t.Fatalf("login certo: %d %s", loRec.Code, loRec.Body)
	}
	lcToke := loRec.Result().Cookies()[0].Value

	pedir(loServ, http.MethodPost, "/api/auth/sair", "", lcToke)
	if loRec := pedir(loServ, http.MethodGet, "/api/auth/eu", "", lcToke); loRec.Code != http.StatusUnauthorized {
		t.Errorf("sessao continuou valendo depois de sair: %d", loRec.Code)
	}
}

func TestLoginCertoNaoGastaLimite(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	pedir(loServ, http.MethodPost, "/api/auth/cadastro", `{"nome":"Lia","email":"lia@x.com","senha":"senha-da-lia","aceite":true}`, "")
	for range 15 {
		if loRec := pedir(loServ, http.MethodPost, "/api/auth/login", `{"email":"lia@x.com","senha":"senha-da-lia"}`, ""); loRec.Code != http.StatusOK {
			t.Fatalf("login certo bloqueado: %d", loRec.Code)
		}
	}
}

func TestLimiteDeTentativas(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	lcCorp := `{"email":"x@y.com","senha":"errada-123"}`
	for range 10 {
		pedir(loServ, http.MethodPost, "/api/auth/login", lcCorp, "")
	}
	if loRec := pedir(loServ, http.MethodPost, "/api/auth/login", lcCorp, ""); loRec.Code != http.StatusTooManyRequests {
		t.Errorf("11a tentativa: status %d, esperado 429", loRec.Code)
	}
}

func TestApiDesconhecidaEFrontendSemBuild(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	if loRec := pedir(loServ, http.MethodGet, "/api/nao-existe", "", ""); loRec.Code != http.StatusNotFound ||
		!strings.Contains(loRec.Body.String(), "erro") {
		t.Errorf("api desconhecida: %d %s", loRec.Code, loRec.Body)
	}
	loRec := pedir(loServ, http.MethodGet, "/dashboard", "", "")
	if loRec.Header().Get("X-Frame-Options") != "DENY" {
		t.Error("sem cabecalhos de seguranca")
	}
}

func TestSoODonoAssumeAFamilia1(t *testing.T) {
	casos := []struct {
		nome        string
		producao    bool
		dono, email string
		podeAssumir bool
	}{
		{"dev sem dono configurado", false, "", "qualquer@x.com", true},
		{"producao sem dono: ninguem", true, "", "qualquer@x.com", false},
		{"producao, e-mail do dono", true, "Gabriel@X.com", "gabriel@x.com", true},
		{"producao, estranho", true, "gabriel@x.com", "estranho@x.com", false},
	}
	for _, c := range casos {
		loServ, loAuth := servidorTeste(nil)
		loServ.ComProducao(c.producao, c.dono)
		pedir(loServ, http.MethodPost, "/api/auth/cadastro",
			`{"nome":"X","email":"`+c.email+`","senha":"senha-qualquer","aceite":true}`, "")
		if loAuth.dono != c.podeAssumir {
			t.Errorf("%s: podeAssumir = %v, esperado %v", c.nome, loAuth.dono, c.podeAssumir)
		}
	}
}

func TestCabecalhosConviteECookieEmProducao(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	loServ.ComProducao(true, "")

	loRec := pedir(loServ, http.MethodGet, "/api/convite/CONVITE123", "", "")
	if loRec.Code != http.StatusOK || !strings.Contains(loRec.Body.String(), "Família da Ana") {
		t.Errorf("convite valido: %d %s", loRec.Code, loRec.Body)
	}
	loCabe := loRec.Header()
	if !strings.Contains(loCabe.Get("Content-Security-Policy"), "default-src 'self'") ||
		!strings.Contains(loCabe.Get("Strict-Transport-Security"), "includeSubDomains") {
		t.Errorf("cabecalhos de seguranca em producao = %v", loCabe)
	}
	if loRec := pedir(loServ, http.MethodGet, "/api/convite/CHUTE", "", ""); loRec.Code != http.StatusNotFound {
		t.Errorf("convite invalido: %d", loRec.Code)
	}

	// em producao o cookie e Secure mesmo sem X-Forwarded-Proto
	loRec = pedir(loServ, http.MethodPost, "/api/auth/cadastro", `{"nome":"Y","email":"y@x.com","senha":"senha-qualquer","aceite":true}`, "")
	if loCook := loRec.Result().Cookies(); len(loCook) != 1 || !loCook[0].Secure {
		t.Errorf("cookie em producao sem Secure: %+v", loCook)
	}
}

func TestBarraRequisicaoDeOutroSite(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	casos := []struct {
		nome, cabe, valor string
		barra             bool
	}{
		{"form de outro site (login CSRF)", "Sec-Fetch-Site", "cross-site", true},
		{"subdominio irmao", "Sec-Fetch-Site", "same-site", true},
		{"navegador antigo, Origin de fora", "Origin", "https://golpe.example", true},
		{"o proprio site", "Sec-Fetch-Site", "same-origin", false},
		{"Origin do proprio host", "Origin", "http://example.com", false},
		// atras do proxy do Vite: o navegador diz same-origin e a Origin e a porta do Vite
		{"dev atras do proxy", "Sec-Fetch-Site+Origin", "same-origin|http://localhost:5173", false},
		{"cross-site com Origin igual nao engana", "Sec-Fetch-Site+Origin", "cross-site|http://example.com", true},
	}
	for _, c := range casos {
		loReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"a@b.com","senha":"x"}`))
		if lcSite, lcOrig, llDois := strings.Cut(c.valor, "|"); llDois {
			loReq.Header.Set("Sec-Fetch-Site", lcSite)
			loReq.Header.Set("Origin", lcOrig)
		} else {
			loReq.Header.Set(c.cabe, c.valor)
		}
		loRec := httptest.NewRecorder()
		loServ.Rotas().ServeHTTP(loRec, loReq)
		if (loRec.Code == http.StatusForbidden) != c.barra {
			t.Errorf("%s: status %d", c.nome, loRec.Code)
		}
	}
}

func TestIPForjadoNaoFogeDoLimite(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	lnBarr := 0
	for i := range 15 {
		loReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"alvo@x.com","senha":"chute-123"}`))
		// atacante inventa um IP novo a cada tentativa; o proxy anexa o IP real no fim
		loReq.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.%d, 200.1.1.1", i))
		loRec := httptest.NewRecorder()
		loServ.Rotas().ServeHTTP(loRec, loReq)
		if loRec.Code == http.StatusTooManyRequests {
			lnBarr++
		}
	}
	if lnBarr == 0 {
		t.Error("15 chutes com IP forjado e nenhum bloqueio")
	}
}

func TestCorpoGiganteRecusado(t *testing.T) {
	loServ, _ := servidorTeste(&assistenteFalso{})
	lcCorp := `{"pergunta":"oi","historico":[{"papel":"usuario","conteudo":"` + strings.Repeat("a", 200<<10) + `"}]}`
	if loRec := pedir(loServ, http.MethodPost, "/api/chat", lcCorp, "tok-1"); loRec.Code != http.StatusBadRequest {
		t.Errorf("corpo de 200 KB: status %d, esperado 400", loRec.Code)
	}
}

// ataques pela URL: path traversal tentando ler arquivo do servidor, e rota de API inventada
func TestAtaquesPelaURL(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	for _, lcRota := range []string{
		"/../../etc/passwd",
		"/%2e%2e/%2e%2e/go.mod",
		"/..%2f..%2fgo.mod",
		"/assets/../../../../windows/win.ini",
		"/api/../go.mod",
	} {
		loRec := pedir(loServ, http.MethodGet, lcRota, "", "")
		lcCorp := loRec.Body.String()
		if strings.Contains(lcCorp, "module github.com") || strings.Contains(lcCorp, "root:") ||
			strings.Contains(lcCorp, "[fonts]") {
			t.Errorf("%s vazou arquivo do servidor: %.80q", lcRota, lcCorp)
		}
	}

	// id na URL que nao e numero nao chega no banco
	if loRec := pedir(loServ, http.MethodPut, "/api/transacoes/1%20OR%201=1/categoria", `{}`, "tok-1"); loRec.Code != http.StatusBadRequest {
		t.Errorf("id com SQL na URL: status %d, esperado 400", loRec.Code)
	}
}
