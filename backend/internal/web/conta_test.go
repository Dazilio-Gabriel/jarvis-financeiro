package web

import (
	"net/http"
	"strings"
	"testing"
)

// contaDeTeste cadastra a Bia e devolve o token da sessao dela
func contaDeTeste(t *testing.T, poServ *Servidor, pcMail string) string {
	t.Helper()
	loRec := pedir(poServ, http.MethodPost, "/api/auth/cadastro",
		`{"nome":"Bia","email":"`+pcMail+`","senha":"senha-forte-1","aceite":true}`, "")
	if loRec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", loRec.Code, loRec.Body)
	}
	return loRec.Result().Cookies()[0].Value
}

func TestApagarContaExigeASenhaDeNovo(t *testing.T) {
	loServ, loAuth := servidorTeste(nil)
	lcToke := contaDeTeste(t, loServ, "bia@exemplo.com")

	// sessao aberta nao basta: sem senha, ou com a errada, nada some
	for lcNome, lcCorp := range map[string]string{
		"sem senha":    `{}`,
		"senha errada": `{"senha":"nao-e-essa"}`,
		"so o e-mail":  `{"confirmacao":"bia@exemplo.com"}`, // atalho da conta Google nao vale para quem tem senha
	} {
		if loRec := pedir(loServ, http.MethodDelete, "/api/conta", lcCorp, lcToke); loRec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d %s", lcNome, loRec.Code, loRec.Body)
		}
	}
	if len(loAuth.apagados) != 0 {
		t.Fatalf("conta apagada sem a senha certa: %v", loAuth.apagados)
	}

	loRec := pedir(loServ, http.MethodDelete, "/api/conta", `{"senha":"senha-forte-1"}`, lcToke)
	if loRec.Code != http.StatusOK || !strings.Contains(loRec.Body.String(), `"familia_apagada":true`) {
		t.Fatalf("apagar: %d %s", loRec.Code, loRec.Body)
	}
	if len(loAuth.apagados) != 1 {
		t.Errorf("apagados = %v", loAuth.apagados)
	}
	// o cookie e mandado embora e a sessao antiga nao abre mais nada
	loCook := loRec.Result().Cookies()
	if len(loCook) != 1 || loCook[0].Name != cCookie || loCook[0].MaxAge >= 0 {
		t.Errorf("cookie depois de apagar = %+v", loCook)
	}
	if loRec := pedir(loServ, http.MethodGet, "/api/auth/eu", "", lcToke); loRec.Code != http.StatusUnauthorized {
		t.Errorf("sessao continuou valendo depois de apagar a conta: %d", loRec.Code)
	}
	// e o e-mail fica livre para um cadastro novo
	contaDeTeste(t, loServ, "bia@exemplo.com")
}

func TestApagarContaDoGoogleConfirmaPeloEmail(t *testing.T) {
	loServ, loAuth := servidorTeste(nil)
	lcToke := contaDeTeste(t, loServ, "bia@exemplo.com")
	loAuth.senhas["bia@exemplo.com"] = "" // conta criada pelo Google nao tem senha

	for lcNome, lcCorp := range map[string]string{
		"sem confirmacao":  `{}`,
		"e-mail de outro":  `{"confirmacao":"outra@exemplo.com"}`,
		"senha no lugar":   `{"senha":"senha-forte-1"}`,
		"confirmacao oca":  `{"confirmacao":"  "}`,
		"quase o e-mail":   `{"confirmacao":"bia@exemplo.co"}`,
		"e-mail com sobra": `{"confirmacao":"bia@exemplo.com.br"}`,
	} {
		if loRec := pedir(loServ, http.MethodDelete, "/api/conta", lcCorp, lcToke); loRec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d %s", lcNome, loRec.Code, loRec.Body)
		}
	}
	if len(loAuth.apagados) != 0 {
		t.Fatalf("conta apagada sem confirmar: %v", loAuth.apagados)
	}

	// caixa e espaco em volta nao atrapalham quem digitou certo
	if loRec := pedir(loServ, http.MethodDelete, "/api/conta", `{"confirmacao":" Bia@Exemplo.com "}`, lcToke); loRec.Code != http.StatusOK {
		t.Errorf("confirmacao certa: %d %s", loRec.Code, loRec.Body)
	}
}

func TestContaDoAdministradorNaoSeApagaPelaTela(t *testing.T) {
	loServ, loAuth := servidorTeste(nil)
	loServ.ComProducao(true, "dono@exemplo.com")
	lcToke := contaDeTeste(t, loServ, "dono@exemplo.com")

	// sessao roubada do dono nao pode levar a familia 1 inteira junto
	if loRec := pedir(loServ, http.MethodDelete, "/api/conta", `{"senha":"senha-forte-1"}`, lcToke); loRec.Code != http.StatusForbidden {
		t.Errorf("status %d %s", loRec.Code, loRec.Body)
	}
	if len(loAuth.apagados) != 0 {
		t.Errorf("a conta do dono foi apagada: %v", loAuth.apagados)
	}
}

func TestApagarContaContaTentativaDeSenha(t *testing.T) {
	loServ, loAuth := servidorTeste(nil)
	lcToke := contaDeTeste(t, loServ, "bia@exemplo.com")

	// quem pegou a sessao aberta nao ganha chute infinito na senha
	for range 10 {
		pedir(loServ, http.MethodDelete, "/api/conta", `{"senha":"chute"}`, lcToke)
	}
	if loRec := pedir(loServ, http.MethodDelete, "/api/conta", `{"senha":"senha-forte-1"}`, lcToke); loRec.Code != http.StatusTooManyRequests {
		t.Errorf("depois de 10 senhas erradas: status %d", loRec.Code)
	}
	if len(loAuth.apagados) != 0 {
		t.Errorf("apagou mesmo bloqueado: %v", loAuth.apagados)
	}
}

func TestEuDizSeTemSenhaEQuandoConsentiu(t *testing.T) {
	loServ, _ := servidorTeste(nil)
	lcToke := contaDeTeste(t, loServ, "bia@exemplo.com")

	loRec := pedir(loServ, http.MethodGet, "/api/auth/eu", "", lcToke)
	// a tela "Minha conta" decide por este campo se pede a senha ou o e-mail para confirmar
	if !strings.Contains(loRec.Body.String(), `"tem_senha"`) {
		t.Errorf("resposta sem tem_senha: %s", loRec.Body)
	}
}
