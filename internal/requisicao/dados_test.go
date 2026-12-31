package requisicao

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDadosViramTags(t *testing.T) {
	dados, err := lerLinhas([]byte("\ufeff" + `[
		{"email": "ana@x.com", "senha": "a\"b\\c", "idade": 30, "ativo": true, "data de nascimento": "2000"},
		{"email": "Zé & cia", "idade": 1.50, "endereço": {"n": 1}}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	r := Requisicao{
		URL:        "http://a/@email?e=@email",
		Cabecalhos: map[string]string{"X": "@senha"},
		Corpo:      json.RawMessage(`{"e":"@email","s":"@senha","i":"@idade","t":"tem @idade","a":"@ativo","d":"@data_de_nascimento","o":"@endereço"}`),
	}
	for numero, quer := range map[int]struct{ url, x, corpo string }{
		1: {"http://a/ana@x.com?e=ana%40x.com", `a"b\c`, `{"e":"ana@x.com","s":"a\"b\\c","i":30,"t":"tem 30","a":true,"d":"2000","o":null}`},
		2: {"http://a/Z%C3%A9%20&%20cia?e=Z%C3%A9+%26+cia", "", `{"e":"Zé & cia","s":null,"i":1.50,"t":"tem 1.50","a":null,"d":null,"o":{"n":1}}`},
		3: {"http://a/ana@x.com?e=ana%40x.com", `a"b\c`, ""}, // volta à primeira linha
	} {
		veio, usados := r.Preencher(numero, dados)
		if veio.URL != quer.url || veio.Cabecalhos["X"] != quer.x || quer.corpo != "" && string(veio.Corpo) != quer.corpo || !json.Valid(veio.Corpo) {
			t.Errorf("%d: %s | %q | %s", numero, veio.URL, veio.Cabecalhos["X"], veio.Corpo)
		}
		if linha := map[int]string{1: "linha=1", 2: "linha=2", 3: "linha=1"}[numero]; usados != linha {
			t.Errorf("%d: usados = %q, e não deveria mostrar os dados", numero, usados)
		}
	}
}

func TestListaSimples(t *testing.T) {
	dados, err := lerLinhas([]byte(`["a@x.com", 5]`))
	if err != nil || len(dados) != 2 || len(dados.Campos()) != 1 || dados.Campos()[0] != "valor" {
		t.Errorf("dados = %v, erro %v", dados, err)
	}
}

func TestLerDadosRecusa(t *testing.T) {
	pasta := t.TempDir()
	for nome, conteudo := range map[string]string{
		"foto.png":   "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR",
		"doc.pdf":    "%PDF-1.7\n%\xe2\xe3\xcf\xd3",
		"vazio":      "",
		"lista":      "[]",
		"texto":      `"oi"`,
		"numero":     "5",
		"incompleto": `[{"a": 1}`,
	} {
		arquivo := filepath.Join(pasta, nome)
		if err := os.WriteFile(arquivo, []byte(conteudo), 0o600); err != nil {
			t.Fatal(err)
		}
		if dados, err := LerDados(arquivo); err == nil {
			t.Errorf("%s deveria ser recusado, veio %v", nome, dados)
		}
	}
	for _, arquivo := range []string{pasta, filepath.Join(pasta, "nao-existe")} {
		if _, err := LerDados(arquivo); err == nil {
			t.Errorf("%s deveria ser recusado", arquivo)
		}
	}
}

func TestCaminhoCompleto(t *testing.T) {
	t.Setenv("HOME", "/casa")
	for texto, quer := range map[string]string{
		" /a/b.json ":            "/a/b.json",
		`'/a/com espaço.json'`:   "/a/com espaço.json",
		`/a/com\ espaço.json`:    "/a/com espaço.json",
		"~/b.json":               "/casa/b.json",
		"file:///a/com%20x.json": "/a/com x.json",
	} {
		if veio, err := CaminhoCompleto(texto); err != nil || veio != quer {
			t.Errorf("%q virou %q (%v), quer %q", texto, veio, err, quer)
		}
	}
}
