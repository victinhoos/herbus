package requisicao

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLerArquivos(t *testing.T) {
	for texto, quer := range map[string]map[string]string{
		"":                                 {},
		"/a/cv.pdf":                        {"arquivo": "/a/cv.pdf"},
		"'/a/meu cv.pdf'":                  {"arquivo": "/a/meu cv.pdf"},
		"curriculo: /a/cv.pdf | /a/eu.png": {"curriculo": "/a/cv.pdf", "arquivo": "/a/eu.png"},
		"/a/1.png | /a/2.png":              {"arquivo": "/a/1.png", "arquivo2": "/a/2.png"},
	} {
		veio, err := LerArquivos(texto)
		if err != nil || !reflect.DeepEqual(veio, quer) {
			t.Errorf("%q: %v (%v), quer %v", texto, veio, err, quer)
		}
	}
	for _, texto := range []string{"cv.pdf", "curriculo:", ": /a"} {
		if veio, err := LerArquivos(texto); err == nil {
			t.Errorf("%q deveria ser recusado, veio %v", texto, veio)
		}
	}
	if !ComecaComoCaminho(`C:\docs\cv.pdf`) || ComecaComoCaminho("c: /a/cv.pdf") {
		t.Error("o disco do Windows não é o nome de um campo")
	}
}

func TestLerAnexos(t *testing.T) {
	pasta := t.TempDir()
	pdf := escrever(t, pasta, "cv.pdf", "%PDF-1.4 teste")
	semTipo := escrever(t, pasta, "foto", "\x89PNG\r\n\x1a\n")
	anexos, err := LerAnexos(map[string]string{"b": semTipo, "a": pdf})
	if err != nil || len(anexos) != 2 || anexos[0].Tipo != "application/pdf" || anexos[0].Nome != "cv.pdf" || anexos[1].Tipo != "image/png" {
		t.Errorf("anexos = %+v, erro %v", anexos, err)
	}
	grande := escrever(t, pasta, "grande.pdf", strings.Repeat("a", maximoDoAnexo+1))
	for _, caminho := range []string{grande, pasta, filepath.Join(pasta, "nada.pdf")} {
		if _, err := LerAnexos(map[string]string{"a": caminho}); err == nil {
			t.Errorf("%s deveria ser recusado", caminho)
		}
	}
}

func TestImportarComArquivo(t *testing.T) {
	pasta := t.TempDir()
	pdf := escrever(t, pasta, "cv.pdf", "%PDF")
	item := func(metodo, caminho, corpo string) string {
		return `[{"nome": "A", "metodo": "` + metodo + `", "url": "http://a/", "arquivos": {"cv": "` + caminho + `"}, "corpo": ` + corpo + `}]`
	}
	lista, err := LerRequisicoes(escrever(t, pasta, "r.json", item("POST", "cv.pdf", `{"a": 1}`)))
	if err != nil || lista[0].Arquivos["cv"] != pdf {
		t.Errorf("lista %+v, erro %v", lista, err)
	}
	for nome, conteudo := range map[string]string{
		"GET":             item("GET", "cv.pdf", "null"),
		"corpo sem nomes": item("POST", "cv.pdf", "[1]"),
		"sem o arquivo":   item("POST", "nada.pdf", "null"),
	} {
		if _, err := LerRequisicoes(escrever(t, pasta, "r.json", conteudo)); err == nil {
			t.Errorf("%s: deveria ser recusado", nome)
		}
	}
}
