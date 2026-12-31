package requisicao

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"herbus/internal/config"
)

func TestValidar(t *testing.T) {
	boa := Requisicao{Nome: "Login", Metodo: "POST", URL: "http://localhost:8080/login", Corpo: json.RawMessage(`{"a":1}`)}
	casos := []struct {
		nome  string
		muda  func(*Requisicao)
		passa bool
	}{
		{"completa", func(*Requisicao) {}, true},
		{"sem corpo", func(r *Requisicao) { r.Corpo = nil }, true},
		{"sem nome", func(r *Requisicao) { r.Nome = " " }, false},
		{"metodo estranho", func(r *Requisicao) { r.Metodo = "PEGAR" }, false},
		{"url sem http", func(r *Requisicao) { r.URL = "localhost:8080" }, false},
		{"url sem servidor", func(r *Requisicao) { r.URL = "http://" }, false},
		{"corpo quebrado", func(r *Requisicao) { r.Corpo = json.RawMessage(`{"a":`) }, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := boa
			c.muda(&r)
			if err := r.Validar(); (err == nil) != c.passa {
				t.Errorf("erro = %v, deveria passar = %v", err, c.passa)
			}
		})
	}
}

func TestCabecalhosIdaEVolta(t *testing.T) {
	texto := "Accept: text/html, text/plain | Authorization: Bearer a:b"
	lidos, err := LerCabecalhos(texto)
	if err != nil || lidos["Authorization"] != "Bearer a:b" || EscreverCabecalhos(lidos) != texto {
		t.Errorf("leu %v (%v)", lidos, err)
	}
	if _, err := LerCabecalhos("sem dois pontos"); err == nil {
		t.Error("deveria recusar um cabeçalho sem valor")
	}
}

func TestSalvarECarregar(t *testing.T) {
	for _, variavel := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		t.Setenv(variavel, t.TempDir()) // não mexe nas requisições de verdade
	}
	if lista, err := Carregar(); err != nil || len(lista) != 0 {
		t.Fatalf("na primeira vez: %v, %v", lista, err)
	}
	if err := Salvar([]Requisicao{}); err != nil {
		t.Fatal(err)
	}
	if lista, err := Carregar(); err != nil || lista == nil {
		t.Errorf("depois de apagar todas, a lista deveria ser vazia, e não nil (%v)", err)
	}
	quer := []Requisicao{{Nome: "Busca", Metodo: "GET", URL: "http://localhost/?a=1&b=2", Cabecalhos: map[string]string{"X-Id": "1"}}}
	if err := Salvar(quer); err != nil {
		t.Fatal(err)
	}
	if veio, err := Carregar(); err != nil || !reflect.DeepEqual(veio, quer) {
		t.Errorf("carregou %+v, %v", veio, err)
	}
	arquivo, _ := config.Caminho(nomeDoArquivo)
	if dados, _ := os.ReadFile(arquivo); !strings.Contains(string(dados), "a=1&b=2") {
		t.Errorf("a URL deveria ficar legível no arquivo:\n%s", dados)
	}
}
