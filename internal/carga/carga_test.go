package carga

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"herbus/internal/requisicao"
)

func plano(url string, total int, duracao time.Duration) Plano {
	return Plano{requisicao.Requisicao{Nome: "Criar usuário/teste", Metodo: "POST", URL: url}, total, duracao}
}

func rodar(t *testing.T, p Plano) (Resumo, [][]string) {
	t.Helper()
	teste, err := Iniciar(p, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	teste.Esperar()
	return teste.Resumo(), ler(t, teste.Resumo().Arquivo)
}

func ler(t *testing.T, nome string) [][]string {
	t.Helper()
	f, err := os.Open(nome)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	leitor := csv.NewReader(f)
	leitor.Comma = ';'
	linhas, err := leitor.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return linhas[1:] // sem o cabeçalho
}

func TestCadaRequisicaoViraUmaLinha(t *testing.T) {
	var n atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if corpo, _ := io.ReadAll(r.Body); string(corpo) != `{"a":1}` || r.Header.Get("X-Id") != "7" || r.Method != "POST" {
			t.Errorf("chegou %s %q %v", r.Method, corpo, r.Header)
		}
		if n.Add(1)%2 == 0 {
			w.WriteHeader(404)
		}
	}))
	defer api.Close()
	p := plano(api.URL, 40, 400*time.Millisecond)
	p.Requisicao.Corpo = json.RawMessage("{\n \"a\": 1\n}")
	p.Requisicao.Cabecalhos = map[string]string{"X-Id": "7"}

	r, linhas := rodar(t, p)
	if !r.Acabou || r.Erro != nil || r.Concluidas != 40 || r.PorCodigo[200] != 20 || r.PorCodigo[404] != 20 || r.Erros() != 20 {
		t.Errorf("resumo = %+v", r)
	}
	if r.Decorrido < 350*time.Millisecond {
		t.Errorf("durou %v: as requisições deveriam se espalhar pelo tempo pedido", r.Decorrido)
	}
	vistos := map[string]bool{}
	for _, l := range linhas {
		vistos[l[0]] = true
		if l[5] == "404" && l[6] != "Not Found" {
			t.Errorf("linha = %q", l)
		}
	}
	if len(linhas) != 40 || len(vistos) != 40 {
		t.Errorf("%d linhas, %d números diferentes", len(linhas), len(vistos))
	}
}

func TestSemResposta(t *testing.T) {
	api := httptest.NewServer(nil)
	api.Close() // a porta fica fechada
	r, linhas := rodar(t, plano(api.URL, 3, 30*time.Millisecond))
	if r.PorCodigo[0] != 3 || r.Respondidas() != 0 || r.SemRespostaJa != 3 {
		t.Errorf("resumo = %+v", r)
	}
	if linhas[0][5] != "" || linhas[0][6] != "conexão recusada" {
		t.Errorf("linha = %q", linhas[0])
	}
}

func TestNaoSegueRedirecionamento(t *testing.T) {
	outro := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("foi parar em outro endereço") }))
	defer outro.Close()
	api := httptest.NewServer(http.RedirectHandler(outro.URL, http.StatusMovedPermanently))
	defer api.Close()
	if r, _ := rodar(t, plano(api.URL, 2, 20*time.Millisecond)); r.PorCodigo[301] != 2 {
		t.Errorf("resumo = %+v", r)
	}
}

func TestParar(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer api.Close()
	p := plano(api.URL, 1000, time.Hour)
	p.Requisicao.Metodo = "GET" // assim o servidor percebe quando a conexão cai
	teste, err := Iniciar(p, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond) // a primeira sai na hora e fica sem resposta
	antes := time.Now()
	teste.Parar()
	teste.Esperar()
	r := teste.Resumo()
	if time.Since(antes) > time.Second || !r.Parado || r.Concluidas != 0 || r.Interrompidas != 1 {
		t.Errorf("levou %v, resumo = %+v", time.Since(antes), r)
	}
	if l := ler(t, r.Arquivo); len(l) != 1 || l[0][6] != interrompida {
		t.Errorf("linhas = %q", l)
	}
}

// Uma API que não responde ocupa todas as vagas, e o teste precisa acabar mesmo assim.
func TestAPILentaLimitaAsSimultaneas(t *testing.T) {
	var agora, pico atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		if n := agora.Add(1); n > pico.Load() {
			pico.Store(n)
		}
		time.Sleep(600 * time.Millisecond)
		agora.Add(-1)
	}))
	defer api.Close()
	r, linhas := rodar(t, plano(api.URL, 900, time.Second))
	if pico.Load() > simultaneas || r.Concluidas >= 900 || len(linhas) != r.Concluidas {
		t.Errorf("pico %d, %d linhas, resumo %+v", pico.Load(), len(linhas), r)
	}
}

func TestValidar(t *testing.T) {
	const local, fora = "http://127.0.0.1:8080", "http://exemplo.com"
	casos := []struct {
		url     string
		total   int
		duracao time.Duration
		passa   bool
	}{
		{local, 1000, time.Second, true},
		{local, 1001, time.Second, false},
		{fora, 50, time.Second, true},
		{fora, 51, time.Second, false},
		{"http://localhost.exemplo.com", 51, time.Second, false},
		{local, 0, time.Second, false},
		{local, 1, 0, false},
		{local, MaximoDeRequisicoes + 1, 10 * time.Hour, false},
	}
	for i, c := range casos {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			if err := plano(c.url, c.total, c.duracao).Validar(); (err == nil) != c.passa {
				t.Errorf("erro = %v, deveria passar = %v", err, c.passa)
			}
		})
	}
}
