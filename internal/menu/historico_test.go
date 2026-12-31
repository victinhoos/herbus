package menu

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"herbus/internal/carga"
	"herbus/internal/personagem"
)

func comTestesSalvos(erro error) modelo {
	m := modelo{largura: 150, altura: 30, cursor: 1}
	m.listarTestes = func() ([]carga.Registro, error) {
		return []carga.Registro{{Nome: "novo", Arquivo: "novo.csv"}, {Nome: "velho", Arquivo: "velho.csv"}}, nil
	}
	m.lerTeste = func(arquivo string) (carga.Analise, error) {
		a := carga.Analise{Concluidas: 10, PorCodigo: map[int]int{200: 10}, P50: time.Millisecond, P95: 7 * time.Millisecond, P99: 9 * time.Millisecond}
		if arquivo == "velho.csv" {
			a.P95 = 2 * time.Second
		}
		return a, erro
	}
	return m
}

func TestAbrirUmTesteDoHistorico(t *testing.T) {
	m, ler := enviar(comTestesSalvos(nil), enter, enter)
	if h, _ := m.reacao(); m.atual != telaAnalise || m.analise != nil || h != personagem.Focada {
		t.Fatalf("deveria estar lendo; tela %v", m.atual)
	}
	primeiro := ler()
	m, ler = enviar(m, baixo) // vai para o outro antes de o primeiro chegar
	if m, _ = enviar(m, primeiro); m.analise != nil {
		t.Error("mostrou o teste errado")
	}
	m, _ = enviar(m, ler())
	if h, _ := m.reacao(); m.analise == nil || h != personagem.Preocupada || !strings.Contains(m.verAnalise(temas[0], 14), "p95 2 s · p99 9 ms") {
		t.Errorf("humor %v, análise %+v", h, m.analise)
	}
	var titulos []string
	for range totalDeGraficos {
		titulo, _ := m.montarGrafico(*m.analise)
		titulos = append(titulos, titulo)
		m, _ = enviar(m, direita)
	}
	slices.Sort(titulos)
	if len(slices.Compact(titulos)) != 3 || m.qualGrafico != graficoTempo {
		t.Errorf("gráficos = %v", titulos)
	}
	if m, _ = enviar(m, esc); m.atual != telaHistorico || m.registro != 1 {
		t.Errorf("esc foi para a tela %v, no %d", m.atual, m.registro)
	}
}

func TestTesteQueNaoAbre(t *testing.T) {
	m, ler := enviar(comTestesSalvos(errors.New("Esse teste está vazio.")), enter, enter)
	m, _ = enviar(m, ler())
	if _, fala := m.reacao(); fala != "Esse teste está vazio." {
		t.Errorf("fala = %q", fala)
	}
}

func TestGraficosDoTesteQueAcabou(t *testing.T) {
	m := comTestesSalvos(nil)
	m.atual, m.resumo = telaTeste, carga.Resumo{Acabou: true, Arquivo: "velho.csv"}
	m, ler := enviar(m, letras("g"))
	if m.atual != telaAnalise || m.registro != 1 || ler == nil {
		t.Fatalf("tela %v, registro %d", m.atual, m.registro)
	}
	if m, _ = enviar(m, esc); m.atual != telaTeste {
		t.Errorf("esc deveria voltar ao resultado, foi para %v", m.atual)
	}
}

func TestGrafico(t *testing.T) {
	g := grafico{cheia: []float64{0, 4}, degraus: true, escrever: inteiro, eixo: func(int) string { return "x" }}
	if veio, quer := g.desenhar(temas[0], 6, 2), "4│⠀⠀⣿⣿\n0│⠀⠀⣿⣿\n  x"; veio != quer {
		t.Errorf("degraus:\n%s\nquer:\n%s", veio, quer)
	}
	// Um pico de um só segundo aparece, mesmo com muito mais segundos do que colunas.
	serie := make([]float64, 5000)
	serie[2501] = 9
	pico := grafico{linha: serie, escrever: inteiro, eixo: func(int) string { return "" }}
	if topo, _, _ := strings.Cut(pico.desenhar(temas[0], 42, 3), "\n"); strings.Trim(topo, "9│⠀") == "" {
		t.Errorf("o pico sumiu: %q", topo)
	}
}
