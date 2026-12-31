package carga

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"herbus/internal/requisicao"
)

func plano(url string, porSegundo int, duracao time.Duration) Plano {
	return Plano{
		Chamadas:   []Chamada{{Requisicao: requisicao.Requisicao{Nome: "Criar usuário/teste", Metodo: "POST", URL: url}}},
		PorSegundo: porSegundo,
		Duracao:    duracao,
	}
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
	t.Parallel()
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
	p := plano(api.URL, 20, 2*time.Second)
	p.Chamadas[0].Requisicao.Corpo = json.RawMessage("{\n \"a\": 1\n}")
	p.Chamadas[0].Requisicao.Cabecalhos = map[string]string{"X-Id": "7"}

	r, linhas := rodar(t, p)
	if !r.Acabou || r.Erro != nil || r.Concluidas != 40 || r.PorCodigo[200] != 20 || r.PorCodigo[404] != 20 || r.Erros() != 20 {
		t.Errorf("resumo = %+v", r)
	}
	if r.Decorrido < 2*time.Second {
		t.Errorf("durou %v, quer 2s", r.Decorrido)
	}
	// As 20 primeiras saem juntas, e as outras 20, um segundo depois.
	porNumero := map[int]time.Time{}
	for _, l := range linhas {
		n, _ := strconv.Atoi(l[0])
		porNumero[n], _ = time.Parse("2006-01-02 15:04:05.000", l[1])
	}
	if junto := porNumero[20].Sub(porNumero[1]).Abs(); junto > 300*time.Millisecond {
		t.Errorf("a primeira rodada levou %v para sair", junto)
	}
	if espera := porNumero[21].Sub(porNumero[1]); espera < 700*time.Millisecond || espera > 1500*time.Millisecond {
		t.Errorf("a segunda rodada saiu %v depois da primeira, quer 1s", espera)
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
	t.Parallel()
	api := httptest.NewServer(nil)
	api.Close() // a porta fica fechada
	r, linhas := rodar(t, plano(api.URL, 3, time.Second))
	if r.PorCodigo[0] != 3 || r.Respondidas() != 0 || r.SemRespostaJa != 3 {
		t.Errorf("resumo = %+v", r)
	}
	if linhas[0][5] != "" || linhas[0][6] != "conexão recusada" {
		t.Errorf("linha = %q", linhas[0])
	}
}

func TestNaoSegueRedirecionamento(t *testing.T) {
	t.Parallel()
	outro := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("foi parar em outro endereço") }))
	defer outro.Close()
	api := httptest.NewServer(http.RedirectHandler(outro.URL, http.StatusMovedPermanently))
	defer api.Close()
	if r, _ := rodar(t, plano(api.URL, 2, time.Second)); r.PorCodigo[301] != 2 {
		t.Errorf("resumo = %+v", r)
	}
}

func TestParar(t *testing.T) {
	t.Parallel()
	api := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer api.Close()
	p := plano(api.URL, 1, time.Hour)
	p.Chamadas[0].Requisicao.Metodo = "GET" // assim o servidor percebe quando a conexão cai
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
	antes := simultaneas
	simultaneas = 50
	t.Cleanup(func() { simultaneas = antes })
	var agora, pico atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		if n := agora.Add(1); n > pico.Load() {
			pico.Store(n)
		}
		time.Sleep(600 * time.Millisecond)
		agora.Add(-1)
	}))
	defer api.Close()
	r, linhas := rodar(t, plano(api.URL, 200, time.Second))
	if int(pico.Load()) > simultaneas || r.Concluidas >= 200 || len(linhas) != r.Concluidas {
		t.Errorf("pico %d, %d linhas, resumo %+v", pico.Load(), len(linhas), r)
	}
}

func TestValidar(t *testing.T) {
	const local, fora = "http://127.0.0.1:8080", "http://exemplo.com"
	casos := []struct {
		url        string
		porSegundo int
		duracao    time.Duration
		passa      bool
	}{
		{local, 1000, time.Second, true},
		{local, 20_000, time.Second, true},
		{fora, 50, time.Second, true},
		{fora, 51, time.Second, false},
		{"http://localhost.exemplo.com", 51, time.Second, false},
		{local, 0, time.Second, false},
		{local, 1, 0, false},
		{local, 1000, 1000 * time.Second, true},
		{local, 1000, 1001 * time.Second, false},
	}
	for i, c := range casos {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			if err := plano(c.url, c.porSegundo, c.duracao).Validar(); (err == nil) != c.passa {
				t.Errorf("erro = %v, deveria passar = %v", err, c.passa)
			}
		})
	}
}

func TestTagsMudamEmCadaRequisicao(t *testing.T) {
	t.Parallel()
	var recebidos sync.Map
	api := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		corpo, _ := io.ReadAll(r.Body)
		recebidos.Store(r.URL.Path+" "+string(corpo), true)
	}))
	defer api.Close()
	p := plano(api.URL+"/@id", 30, time.Second)
	p.Chamadas[0].Requisicao.Corpo = json.RawMessage(`{"email": "@aleatorio@outlook.com"}`)
	_, linhas := rodar(t, p)
	for _, l := range linhas {
		// O CSV precisa dizer exatamente o que foi enviado.
		valor := strings.TrimPrefix(strings.Fields(l[7])[1], "@aleatorio=")
		chave := "/" + l[0] + ` {"email":"` + valor + `@outlook.com"}`
		if _, ok := recebidos.LoadAndDelete(chave); !ok || l[3] != api.URL+"/"+l[0] {
			t.Errorf("a API não recebeu %s (linha %q)", chave, l)
		}
	}
	if len(linhas) != 30 {
		t.Errorf("%d linhas", len(linhas))
	}
}

// Um GET e um POST juntos: cada um com a sua carga, a sua conta e os seus dados.
func TestVariasRequisicoesJuntas(t *testing.T) {
	t.Parallel()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer api.Close()
	p := plano(api.URL+"/@valor", 10, 2*time.Second)
	p.Chamadas = append(p.Chamadas, Chamada{Requisicao: requisicao.Requisicao{Nome: "Buscar", Metodo: "GET", URL: api.URL + "/@id"}})
	p.Chamadas[0].Dados = requisicao.Dados{{"valor": json.RawMessage(`"a"`)}, {"valor": json.RawMessage(`"b"`)}}
	r, linhas := rodar(t, p)
	if r.Total != 40 || r.Concluidas != 40 || len(r.Partes) != 2 {
		t.Fatalf("resumo = %+v", r)
	}
	if post, get := r.Partes[0], r.Partes[1]; post.Concluidas != 20 || post.PorcentoDeErros() != 100 || get.Concluidas != 20 || get.Erros != 0 || get.Nome != "Buscar" {
		t.Errorf("partes = %+v", r.Partes)
	}
	vistas, naPrimeira := map[string]int{}, map[string]int{}
	for _, l := range linhas {
		vistas[l[2]+" "+strings.TrimPrefix(l[3], api.URL)+" "+l[8]]++
		if n, _ := strconv.Atoi(l[0]); n <= 20 {
			naPrimeira[l[2]]++
		}
	}
	if vistas["POST /a Criar usuário/teste"] != 10 || vistas["POST /b Criar usuário/teste"] != 10 || vistas["GET /20 Buscar"] != 1 {
		t.Errorf("linhas = %v", vistas)
	}
	if naPrimeira["GET"] != 10 || naPrimeira["POST"] != 10 {
		t.Errorf("a primeira rodada teve %v, quer 10 de cada", naPrimeira)
	}
}

// Juntar requisições não pode passar dos limites.
func TestLimiteValeParaASoma(t *testing.T) {
	const local, fora = "http://localhost", "http://exemplo.com"
	for i, c := range []struct {
		urls       []string
		porSegundo int
		passa      bool
	}{
		{[]string{local, local}, 500, true},
		{[]string{local, local}, 5000, true},
		{[]string{local, fora}, 25, true},
		{[]string{local, fora}, 26, false},
		{nil, 1, false},
	} {
		p := Plano{PorSegundo: c.porSegundo, Duracao: time.Second}
		for _, u := range c.urls {
			p.Chamadas = append(p.Chamadas, Chamada{Requisicao: requisicao.Requisicao{Nome: "A", Metodo: "GET", URL: u}})
		}
		if err := p.Validar(); (err == nil) != c.passa {
			t.Errorf("%d: erro = %v, deveria passar = %v", i, err, c.passa)
		}
	}
}
