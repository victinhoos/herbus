package menu

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"herbus/internal/carga"
	"herbus/internal/config"
	"herbus/internal/letreiro"
	"herbus/internal/personagem"
	"herbus/internal/requisicao"
)

// todasAsTelas passa por tudo que o painel pode mostrar.
func todasAsTelas(base modelo) []modelo {
	var telas []modelo
	for i := range itens {
		m := base
		m.cursor = i
		telas = append(telas, m)
		if itens[i].destino != telaSair {
			m.atual = itens[i].destino
			telas = append(telas, m)
		}
	}
	for i := range temas {
		m := base
		m.atual, m.opcao, m.cfg.Tema = telaConfig, i%totalOpcoes, temas[i].nome
		telas = append(telas, m)
	}
	for _, atual := range []tela{telaRequisicoes, telaFormulario, telaDetalhes, telaImportar, telaTags, telaTeste} {
		m := base
		m.dados = requisicao.Dados{{strings.Repeat("campo", 20): nil, "a": nil}}
		m.pasta, m.itemNaPasta = strings.Repeat("/pasta", 40), 5
		for range 9 {
			m.itens = append(m.itens, requisicao.Item{Nome: strings.Repeat("a", 99)})
		}
		m.valores = [botaoIniciar]int{1_000_000, 23, 59, 59}
		m.resumo = carga.Resumo{Total: 1_000_000, Concluidas: 999_999, PorCodigo: map[int]int{0: 333_333, 200: 333_333, 404: 333_333},
			Media: 9999 * time.Millisecond, Maxima: 9999 * time.Millisecond, Decorrido: 23 * time.Hour, Acabou: true,
			Arquivo: "resultados/2026-12-31_15-04-05.000_" + strings.Repeat("a", 40) + ".csv"}
		m.atual, m.escolhida = atual, 4
		for i := range 9 {
			longo := strings.Repeat("muito longo ", 20)
			m.lista = append(m.lista, requisicao.Requisicao{Nome: longo, Metodo: "DELETE", URL: "http://a/" + longo, Dados: "/a/" + longo})
			m.anexos = append(m.anexos, []requisicao.Anexo{{Nome: longo, Conteudo: make([]byte, 99_999)}})
			m.campos[i%totalCampos] = novoCampo(longo)
		}
		telas = append(telas, m)
		if atual == telaRequisicoes || atual == telaDetalhes || atual == telaTeste { // várias juntas
			m.lista = slices.Clone(m.lista)
			for i := range m.lista {
				m.lista[i].Nome = fmt.Sprint(i, m.lista[i].Nome)
				m.marcadas = append(m.marcadas, m.lista[i].Nome)
				m.resumo.Partes = append(m.resumo.Partes, carga.Parte{Nome: m.lista[i].Nome, Metodo: "DELETE", Concluidas: 1, Erros: 1, Media: 9999 * time.Millisecond})
			}
			telas = append(telas, m)
			m.resumo.Acabou = false
			telas = append(telas, m)
		}
	}
	// O Histórico: a lista e os gráficos, com pouco e com muito.
	registros := []carga.Registro{}
	for range 9 {
		registros = append(registros, carga.Registro{Nome: strings.Repeat("muito longo ", 9)})
	}
	grande := carga.Analise{Concluidas: 1_000_000, Erros: 666_666, PorCodigo: map[int]int{0: 333_333, 200: 333_333, 404: 333_333}, Duracao: 24 * time.Hour,
		Media: 9999 * time.Millisecond, P50: 9999 * time.Millisecond, P95: 9999 * time.Millisecond, P99: 9999 * time.Millisecond, Maxima: 9999 * time.Millisecond}
	for i := range 5000 {
		grande.Segundos = append(grande.Segundos, carga.Segundo{P50: time.Duration(i), P95: 9999 * time.Millisecond, Respostas: i * 100, Falhas: i})
		grande.Faixas = append(grande.Faixas, i)
	}
	for _, a := range []*carga.Analise{nil, {}, &grande, {Concluidas: 1, Segundos: []carga.Segundo{{P50: 1, P95: 1, Respostas: 1}}, Faixas: []int{1}}} {
		for g := range totalDeGraficos {
			m := base
			m.atual, m.registros, m.registro, m.analise, m.qualGrafico, m.voltarDaqui = telaAnalise, registros, 4, a, g, telaHistorico
			telas = append(telas, m)
			m.atual = telaHistorico
			telas = append(telas, m)
		}
	}
	for h, i := personagem.Neutra, 0; i < 8; h, i = h.Proximo(), i+1 {
		m := base
		m.atual, m.galeria = telaExpressoes, h
		telas = append(telas, m)
	}
	return telas
}

func TestFonteGrande(t *testing.T) {
	casos := []struct {
		largura, altura int
		usa             bool
	}{
		{200, 60, true},
		{150, 16, true}, // painel do vscode
		{80, 24, true},
		{42, 15, true},  // o mínimo
		{41, 15, false}, // falta uma coluna
		{42, 14, false}, // falta uma linha
	}
	semDesenho, _, _ := strings.Cut(letreiro.Escrever("□"), "\n")
	for _, c := range casos {
		t.Run(fmt.Sprintf("%dx%d", c.largura, c.altura), func(t *testing.T) {
			base := modelo{largura: c.largura, altura: c.altura, cfg: config.Config{FonteGrande: true}}
			if usa := base.fonteGrande(); usa != c.usa {
				t.Fatalf("usa a fonte grande = %v, quer %v", usa, c.usa)
			}
			for _, m := range todasAsTelas(base) {
				tela := m.View()
				if w, h := lipgloss.Size(tela); w > c.largura || h > c.altura {
					t.Errorf("ocupa %dx%d e não cabe:\n%s", w, h, tela)
				}
				if painel := m.painel(temas[0], ""); strings.Contains(painel, semDesenho) {
					t.Errorf("falta o desenho de alguma letra:\n%s", painel)
				}
			}
		})
	}
}

func TestTemaPintaAJanelaInteira(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor) // nos testes não há terminal, e as cores ficam desligadas
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })

	m, _ := enviar(modelo{cfg: config.Config{Tema: "Matrix"}}, tea.WindowSizeMsg{Width: 100, Height: 30})
	linhas := strings.Split(m.View(), "\n")
	if len(linhas) != 30 {
		t.Errorf("pintou %d linhas, quer 30", len(linhas))
	}
	for i, l := range linhas {
		if w := lipgloss.Width(l); w != 100 {
			t.Errorf("linha %d: pintou %d colunas, quer 100", i, w)
		}
		// Depois de cada zerar, a primeira coisa tem que ser o fundo preto de volta.
		for _, trecho := range strings.Split(strings.TrimSuffix(l, zerar), zerar) {
			cores, _, _ := strings.Cut(trecho, "m")
			if !strings.HasSuffix(cores, "48;2;0;0;0") {
				t.Fatalf("linha %d: trecho sem o fundo do tema: %q", i, trecho)
			}
		}
	}
}
