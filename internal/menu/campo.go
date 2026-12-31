package menu

import (
	"slices"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// campo é uma linha de texto editável.
type campo struct {
	texto  string
	cursor int // posição em letras, de 0 até o fim do texto
}

func novoCampo(texto string) campo {
	return campo{texto, len([]rune(texto))}
}

// tecla aplica uma tecla de edição e devolve o campo alterado.
func (c campo) tecla(msg tea.KeyMsg) campo {
	letras := []rune(c.texto)
	switch msg.Type {
	case tea.KeyLeft:
		c.cursor = max(0, c.cursor-1)
	case tea.KeyRight:
		c.cursor = min(len(letras), c.cursor+1)
	case tea.KeyHome:
		c.cursor = 0
	case tea.KeyEnd:
		c.cursor = len(letras)
	case tea.KeyBackspace:
		if c.cursor > 0 {
			letras = slices.Delete(letras, c.cursor-1, c.cursor)
			c.cursor--
		}
	case tea.KeyDelete:
		if c.cursor < len(letras) {
			letras = slices.Delete(letras, c.cursor, c.cursor+1)
		}
	case tea.KeyRunes, tea.KeySpace: // digitado ou colado
		if msg.Alt {
			break
		}
		novas := []rune(strings.Map(emUmaLinha, string(msg.Runes)))
		letras = slices.Insert(letras, c.cursor, novas...)
		c.cursor += len(novas)
	}
	c.texto = string(letras)
	return c
}

// emUmaLinha troca quebras de linha por espaço, para colar um JSON de várias linhas,
// e descarta os outros caracteres invisíveis.
func emUmaLinha(r rune) rune {
	switch {
	case r == '\n' || r == '\r' || r == '\t':
		return ' '
	case !unicode.IsPrint(r):
		return -1
	}
	return r
}

// ver mostra o trecho do texto que cabe na largura. Com o campo ativo, o trecho
// acompanha o cursor. Vazio, ele mostra o exemplo.
func (c campo) ver(t tema, largura int, ativo bool, exemplo string) string {
	letras := []rune(c.texto)
	if !ativo {
		if c.texto == "" {
			return t.apagar(cortar(exemplo, largura))
		}
		return cortar(c.texto, largura)
	}
	inicio := max(0, c.cursor-largura+1)
	sobCursor, depois := " ", ""
	if c.cursor < len(letras) {
		sobCursor, depois = string(letras[c.cursor]), string(letras[c.cursor+1:])
	} else if c.texto == "" {
		depois = exemplo
	}
	cursor := lipgloss.NewStyle().Reverse(true).Foreground(t.destaque).Render(sobCursor)
	depois = cortar(depois, largura-(c.cursor-inicio)-1)
	if c.texto == "" {
		depois = t.apagar(depois)
	}
	return string(letras[inicio:c.cursor]) + cursor + depois
}

// cortar limita o texto à largura, em colunas.
func cortar(texto string, largura int) string {
	if largura <= 0 {
		return ""
	}
	if lipgloss.Width(texto) <= largura {
		return texto
	}
	return lipgloss.NewStyle().MaxWidth(largura-1).Render(texto) + "…"
}

// cortarInicio é como cortar, mas mantém o fim do texto.
func cortarInicio(texto string, largura int) string {
	if lipgloss.Width(texto) <= largura {
		return texto
	}
	letras := []rune(texto)
	for len(letras) > 0 && lipgloss.Width(string(letras)) >= largura {
		letras = letras[1:]
	}
	return "…" + string(letras)
}
