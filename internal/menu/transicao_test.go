package menu

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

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

func TestMudarDeHumorPassaPorUmaPiscada(t *testing.T) {
	m := esperar(modelo{}, 10)
	m, _ = enviar(m, cima) // Play → Exit: Focada → Triste

	if c := m.cenaAtual(); c.humor != personagem.Focada || !c.piscando {
		t.Errorf("no começo: %v, piscando %v; quer Focada de olhos fechados", c.humor, c.piscando)
	}
	if c := esperar(m, quadrosHumor/2).cenaAtual(); c.humor != personagem.Triste || !c.piscando {
		t.Errorf("no meio: %v, piscando %v; quer Triste de olhos fechados", c.humor, c.piscando)
	}
	if c := esperar(m, quadrosHumor).cenaAtual(); c.humor != personagem.Triste || c.piscando {
		t.Errorf("no fim: %v, piscando %v; quer Triste de olhos abertos", c.humor, c.piscando)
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
