package menu

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// colunaDoLogo devolve a coluna em que o logo começa na tela, ou -1 se não aparece.
func colunaDoLogo(tela string, l logo) int {
	for _, linha := range strings.Split(tela, "\n") {
		if antes, _, achou := strings.Cut(linha, l[0]); achou {
			return lipgloss.Width(antes)
		}
	}
	return -1
}

func TestLogoSeAdaptaAJanela(t *testing.T) {
	casos := []struct {
		nome            string
		largura, altura int
		grande, pequeno int // coluna de cada logo
	}{
		{"tela cheia", 200, 60, 149, -1},
		{"painel do vscode", 164, 26, 113, -1},
		{"painel baixo", 150, 16, 99, -1},
		{"janela media", 110, 24, -1, 85},
		{"em cima do painel", 80, 24, -1, 7},
		{"nao cabe", 70, 13, -1, -1},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m, _ := enviar(modelo{}, tea.WindowSizeMsg{Width: c.largura, Height: c.altura})
			tela := m.View()
			if x := colunaDoLogo(tela, logoGrande); x != c.grande {
				t.Errorf("logo grande na coluna %d, quer %d", x, c.grande)
			}
			if x := colunaDoLogo(tela, logoPequeno); x != c.pequeno {
				t.Errorf("logo pequeno na coluna %d, quer %d", x, c.pequeno)
			}
			if w, h := lipgloss.Size(tela); w > c.largura || h > c.altura {
				t.Errorf("tela %dx%d não cabe em %dx%d", w, h, c.largura, c.altura)
			}
		})
	}
}

func TestLinhasDoLogoTemAMesmaLargura(t *testing.T) {
	for _, l := range []logo{logoGrande, logoPequeno} {
		for i, linha := range l {
			if w := lipgloss.Width(linha); w != l.largura() {
				t.Errorf("linha %d de %q: %d colunas, quer %d", i, l[0], w, l.largura())
			}
		}
	}
}
