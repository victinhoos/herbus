package menu

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/carga"
	"herbus/internal/personagem"
)

func esperar(m modelo, quadros int) modelo {
	for range quadros {
		m, _ = enviar(m, quadroMsg{})
	}
	return m
}

func TestTrocaDeTelaVarreDeCimaParaBaixo(t *testing.T) {
	m, _ := enviar(modelo{}, tea.WindowSizeMsg{Width: 150, Height: 16})
	m = esperar(m, 100)
	m, _ = enviar(m, baixo, enter) // abre o Histórico

	if m.atual != telaHistorico {
		t.Fatal("o estado deveria mudar na hora, sem esperar a transição")
	}
	meio := esperar(m, 1).View()
	if !strings.Contains(meio, "  Histórico") || !strings.Contains(meio, "e expressões") {
		t.Errorf("no meio, deveria ter o título novo em cima e a ajuda antiga embaixo:\n%s", meio)
	}
	if w, h := lipgloss.Size(meio); w > 150 || h > 16 {
		t.Errorf("no meio, a tela %dx%d não cabe", w, h)
	}
	if fim := esperar(m, quadrosTroca).View(); strings.Contains(fim, "e expressões") {
		t.Errorf("no fim, ainda sobrou da tela antiga:\n%s", fim)
	}
}

func TestMudarDeHumorAosPoucos(t *testing.T) {
	m := esperar(modelo{}, 20)
	m, _ = enviar(m, cima) // Play → Exit: Focada → Triste
	for quadros, quer := range map[int]float64{0: 0, quadrosHumor / 2: 0.5, quadrosHumor: 1, 3 * quadrosHumor: 1} {
		r := esperar(m, quadros).cenaAtual().rosto
		if r.Antes != personagem.Focada || r.Humor != personagem.Triste || r.Mudanca != quer {
			t.Errorf("depois de %d quadros: %+v, quer a mudança em %v", quadros, r, quer)
		}
	}

	// Mudar de novo no meio continua de onde os olhos estavam.
	for quadros, quer := range map[int]personagem.Rosto{
		2: {Antes: personagem.Focada, Humor: personagem.Focada, Mudanca: 0.2},
		8: {Antes: personagem.Triste, Humor: personagem.Focada, Mudanca: 0.2},
	} {
		if n, _ := enviar(esperar(m, quadros), baixo); n.cenaAtual().rosto != quer {
			t.Errorf("com %d quadros: %+v, quer %+v", quadros, n.cenaAtual().rosto, quer)
		}
	}
}

func TestFalaEDigitada(t *testing.T) {
	m := esperar(modelo{}, 50)
	m, _ = enviar(m, baixo)
	_, inteira := m.reacao()
	if c := esperar(m, 3).cenaAtual(); c.fala != string([]rune(inteira)[:3*letrasPorQuadro]) {
		t.Errorf("depois de 3 quadros: %q", c.fala)
	}
	if c := esperar(m, 30).cenaAtual(); c.fala != inteira {
		t.Errorf("no fim: %q, quer %q", c.fala, inteira)
	}
}

func TestComentarios(t *testing.T) {
	m := comRequisicoes(nil, "A", "B")
	x := letras("x")
	m, _ = enviar(m, enter, x, x)
	if h, _ := m.reacao(); h != personagem.Triste || len(m.lista) != 1 {
		t.Errorf("ao apagar: %v, %d na lista; quer Triste", h, len(m.lista))
	}
	if n, _ := enviar(m, baixo); n.comentando() {
		t.Error("a próxima tecla deveria encerrar o comentário")
	}
	m, _ = enviar(m, enter, letras("e"), letras("2"), tea.KeyMsg{Type: tea.KeyCtrlS})
	if h, _ := m.reacao(); h != personagem.Feliz || m.atual != telaRequisicoes {
		t.Errorf("ao salvar: %v na tela %v (aviso %q); quer Feliz", h, m.atual, m.aviso)
	}
}

// Uma API que falha de vez em quando não pode fazer o rosto tremer.
func TestExpressaoDoTesteMudaUmaVezPorSegundo(t *testing.T) {
	m, falso, _ := nosDetalhes("http://localhost")
	m.noTeste = botaoIniciar
	m, _ = enviar(m, enter)
	mudancas, antes := 0, personagem.Focada
	for i := range 100 { // 5 segundos
		falso.resumo.Concluidas, falso.resumo.PorCodigo = 100, map[int]int{200: 100}
		falso.resumo.Recente = carga.Janela{Concluidas: 100, Erros: 20 * (i % 2)}
		m, _ = enviar(m, quadroMsg{})
		if h, _ := m.reacao(); h != antes {
			mudancas, antes = mudancas+1, h
		}
	}
	if mudancas > 5 {
		t.Errorf("mudou %d vezes em 5 segundos", mudancas)
	}
}
