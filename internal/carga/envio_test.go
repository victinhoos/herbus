package carga

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"herbus/internal/requisicao"
)

// O servidor lê o formulário como qualquer API faria e confere cada byte do arquivo.
func TestEnviaArquivoECampos(t *testing.T) {
	t.Parallel()
	pdf := append([]byte("%PDF-1.4\x00\xff"), bytes.Repeat([]byte("abc\r\n--"), 50_000)...)
	var certas atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arquivo, info, err := r.FormFile("curriculo")
		if err != nil {
			t.Errorf("formulário: %v", err)
			return
		}
		veio, _ := io.ReadAll(arquivo)
		if !bytes.Equal(veio, pdf) || info.Filename != `cv "1" ção.pdf` || info.Header.Get("Content-Type") != "application/pdf" {
			t.Errorf("chegaram %d bytes de %q (%s)", len(veio), info.Filename, info.Header.Get("Content-Type"))
		}
		if r.FormValue("nome") != "Ana" || r.FormValue("idade") != "30" || r.FormValue("tags") != `["a","b"]` || r.Form.Has("vazio") {
			t.Errorf("campos = %v", r.Form)
		}
		certas.Add(1)
	}))
	defer api.Close()
	p := plano(api.URL, 20, 2*time.Second)
	c := &p.Chamadas[0]
	c.Requisicao.Corpo = json.RawMessage(`{"nome": "@quem", "idade": 30, "tags": ["a", "b"], "vazio": null}`)
	c.Requisicao.Cabecalhos = map[string]string{"content-type": "application/json"} // não pode estragar o formulário
	c.Dados = requisicao.Dados{{"quem": json.RawMessage(`"Ana"`)}}
	c.Anexos = []requisicao.Anexo{{Campo: "curriculo", Nome: `cv "1" ção.pdf`, Tipo: "application/pdf", Conteudo: pdf}}
	if r, _ := rodar(t, p); certas.Load() != 40 || r.PorCodigo[200] != 40 {
		t.Errorf("%d certas, resumo %+v", certas.Load(), r)
	}
}

func TestPesoDosArquivos(t *testing.T) {
	p := plano("http://exemplo.com", 10, time.Second)
	p.Chamadas[0].Anexos = []requisicao.Anexo{{Conteudo: make([]byte, 1<<20)}}
	if err := p.Validar(); err != nil || p.Peso() != 10<<20 || p.Pesado() {
		t.Errorf("10 MB por segundo: %v, peso %d", err, p.Peso())
	}
	p.PorSegundo = 11
	if p.Validar() == nil {
		t.Error("fora do computador, 11 MB por segundo deveria ser recusado")
	}
	p.Chamadas[0].Requisicao.URL, p.PorSegundo = "http://localhost", 101
	if err := p.Validar(); err != nil || !p.Pesado() {
		t.Errorf("no computador, só avisa: %v", err)
	}
}
