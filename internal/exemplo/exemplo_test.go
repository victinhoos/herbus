package exemplo

import (
	"net/http/httptest"
	"testing"

	"herbus/internal/carga"
	"herbus/internal/requisicao"
)

func TestRotas(t *testing.T) {
	for caminho, quer := range map[string]int{"/": 200, "/nao-existe": 404} {
		resposta := httptest.NewRecorder()
		rotas().ServeHTTP(resposta, httptest.NewRequest("GET", caminho, nil))
		if resposta.Code != quer {
			t.Errorf("%s respondeu %d, quer %d", caminho, resposta.Code, quer)
		}
		if caminho == "/" && resposta.Body.String() != "Hello World\n" {
			t.Errorf("corpo = %q", resposta.Body)
		}
	}
}

func TestRequisicoesProntasSaoValidasELocais(t *testing.T) {
	for _, r := range Requisicoes() {
		if err := r.Validar(); err != nil || !carga.Local(r.URL) {
			t.Errorf("%+v: %v", r, err)
		}
	}
}

func TestLimparSoMexeNoExemplo(t *testing.T) {
	lista := []requisicao.Requisicao{Requisicoes()[0], {Nome: "Minha", Dados: "/a.json"}}
	lista[0].Dados = "/a.json"
	Limpar(lista)
	if lista[0].Dados != "" || lista[1].Dados != "/a.json" {
		t.Errorf("lista = %+v", lista)
	}
}
