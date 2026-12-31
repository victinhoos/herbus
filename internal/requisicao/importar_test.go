package requisicao

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func escrever(t *testing.T, pasta, nome, conteudo string) string {
	t.Helper()
	arquivo := filepath.Join(pasta, nome)
	if err := os.WriteFile(arquivo, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	return arquivo
}

func TestLerRequisicoes(t *testing.T) {
	pasta := t.TempDir()
	emails := escrever(t, pasta, "emails.csv", "email\na@x.com\n")
	outros := escrever(t, pasta, "outros.csv", "email\nb@x.com\n")
	arquivo := escrever(t, pasta, "r.json", `{"tags": "emails.csv", "requisicoes": [
		{"nome": "Criar\n\u001b[2J", "metodo": "post", "url": "http://a/", "cabecalhos": {"X": "1"}, "corpo": {"e": "@email"}},
		{"nome": "Ver", "url": "http://a/?e=@email", "tags": "outros.csv", "corpo": null}]}`)
	lista, err := LerRequisicoes(arquivo)
	if err != nil || len(lista) != 2 {
		t.Fatalf("lista %+v, erro %v", lista, err)
	}
	if r := lista[0]; r.Nome != "Criar [2J" || r.Metodo != "POST" || r.Dados != emails || r.Cabecalhos["X"] != "1" || string(r.Corpo) != `{"e": "@email"}` {
		t.Errorf("primeira: %+v %s", r, r.Corpo)
	}
	if r := lista[1]; r.Metodo != "GET" || r.Dados != outros || r.Corpo != nil {
		t.Errorf("segunda: %+v", r)
	}

	for nome, conteudo := range map[string]string{
		"lista": `[{"nome": "A", "metodo": "GET", "url": "http://a/"}]`,
		"uma":   `{"nome": "A", "metodo": "GET", "url": "http://a/"}`,
	} {
		if lista, err := LerRequisicoes(escrever(t, pasta, "x.json", conteudo)); err != nil || len(lista) != 1 {
			t.Errorf("%s: %v, %v", nome, lista, err)
		}
	}
	for nome, conteudo := range map[string]string{
		"dados":          `[{"email": "a@x.com", "url": "http://a/"}]`,
		"lista simples":  `["a@x.com"]`,
		"tags e um dado": `{"tags": ["a"], "email": "a@x.com"}`,
	} {
		if lista, err := LerRequisicoes(escrever(t, pasta, "x.json", conteudo)); err != nil || lista != nil {
			t.Errorf("%s não é de requisições: %v, %v", nome, lista, err)
		}
	}
	for nome, conteudo := range map[string]string{
		"csv que nao existe": `{"tags": "nada.csv", "requisicoes": [{"nome": "A", "url": "http://a/"}]}`,
		"sem nome":           `{"requisicoes": [{"url": "http://a/"}]}`,
		"sem url":            `{"requisicoes": [{"nome": "A"}]}`,
		"tipo errado":        `{"requisicoes": [{"nome": 1, "url": "http://a/"}]}`,
		"vazia":              `{"requisicoes": []}`,
		"nao e lista":        `{"requisicoes": 5}`,
		"tags errado":        `{"tags": 5, "requisicoes": [{"nome": "A", "url": "http://a/"}]}`,
		"json quebrado":      `{"requisicoes": [`,
	} {
		if lista, err := LerRequisicoes(escrever(t, pasta, "x.json", conteudo)); err == nil {
			t.Errorf("%s deveria ser recusado, veio %v", nome, lista)
		}
	}
}

func TestJuntarNaoSubstitui(t *testing.T) {
	a := Requisicao{Nome: "A", Metodo: "POST", URL: "http://a/", Corpo: json.RawMessage(`{"x": 1}`)}
	igual, diferente := a, a
	igual.Corpo = json.RawMessage("{\n\"x\":1}")
	diferente.URL = "http://b/"
	lista, novas := Juntar([]Requisicao{a}, []Requisicao{igual, diferente})
	if novas != 1 || len(lista) != 2 || lista[0].URL != "http://a/" || lista[1].Nome != "A 2" {
		t.Errorf("%d novas: %+v", novas, lista)
	}
	if lista, novas = Juntar(lista, []Requisicao{a, diferente}); novas != 0 {
		t.Errorf("importar de novo não deveria repetir: %+v", lista)
	}
}

// Os arquivos da pasta exemplos têm de continuar funcionando.
func TestArquivosDeExemplo(t *testing.T) {
	lista, err := LerRequisicoes("../../exemplos/requisicoes.json")
	if err != nil || len(lista) == 0 {
		t.Fatalf("lista %v, erro %v", lista, err)
	}
	for _, r := range lista {
		dados, err := LerDados(r.Dados)
		if err != nil || !r.UsaDados(dados) {
			t.Errorf("%s não usa %s (%v)", r.Nome, r.Dados, err)
		}
	}
}

// O guia ensina uma IA a criar os arquivos, então os exemplos dele precisam importar e
// a tabela de tags precisa estar completa.
func TestGuiaParaIA(t *testing.T) {
	conteudo, err := os.ReadFile("../../GUIA-PARA-IA.md")
	if err != nil {
		t.Fatal(err)
	}
	guia := strings.ReplaceAll(string(conteudo), "\r\n", "\n")
	for _, tag := range Tags {
		if !strings.Contains(guia, "| `"+tag.Nome+"` |") {
			t.Errorf("falta a tag %s", tag.Nome)
		}
	}
	for _, metodo := range Metodos {
		if !strings.Contains(guia, "`"+metodo+"`") {
			t.Errorf("falta o método %s", metodo)
		}
	}
	bloco := func(tipo string) [][]string {
		return regexp.MustCompile("(?s)```"+tipo+"\n(.*?)```").FindAllStringSubmatch(guia, -1)
	}
	csvs, jsons := bloco("csv"), bloco("json")
	if len(csvs) != 1 || len(jsons) != 3 {
		t.Fatalf("%d csv e %d json", len(csvs), len(jsons))
	}
	pasta := t.TempDir()
	escrever(t, pasta, "logins.csv", csvs[0][1])
	escrever(t, pasta, "curriculo.pdf", "%PDF")
	var todas []Requisicao
	for _, j := range jsons {
		lista, err := LerRequisicoes(escrever(t, pasta, "guia.json", j[1]))
		if err != nil || len(lista) == 0 {
			t.Fatalf("lista %v, erro %v em:\n%s", lista, err, j[1])
		}
		todas = append(todas, lista...)
	}
	for _, r := range todas {
		var dados Dados
		if r.Dados != "" {
			if dados, err = LerDados(r.Dados); err != nil {
				t.Fatal(err)
			}
		}
		cheia, _ := r.Preencher(1, dados)
		if len(cheia.Corpo) > 0 && !json.Valid(cheia.Corpo) || strings.Contains(string(cheia.Corpo), `"@`) {
			t.Errorf("%s enviaria %s", r.Nome, cheia.Corpo)
		}
		if r.Nome == "Entrar" && string(cheia.Corpo) != `{"usuario": "ana", "senha": "SENHA_DE_TESTE_1", "loja": 1}` {
			t.Errorf("corpo = %s", cheia.Corpo)
		}
	}
}
