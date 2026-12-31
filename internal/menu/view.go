package menu

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"herbus/internal/personagem"
)

const (
	corDestaque = lipgloss.Color("212") // rosa
	corApagada  = lipgloss.Color("245") // cinza

	espacoEntre = 3 // colunas entre o painel e a arte
)

var (
	estiloPainel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(corDestaque).
			Padding(0, 2).
			Width(34).
			Height(11) // fixa, para o painel não pular entre as telas
	estiloTitulo      = lipgloss.NewStyle().Bold(true).Foreground(corDestaque)
	estiloSelecionado = lipgloss.NewStyle().Bold(true).Foreground(corDestaque)
	estiloAjuda       = lipgloss.NewStyle().Foreground(corApagada)
	estiloFala        = lipgloss.NewStyle().Italic(true)
	estiloArte        = lipgloss.NewStyle().Foreground(corDestaque).MarginLeft(espacoEntre)
)

// View só desenha: não altera estado nem toma decisões do programa.
func (m modelo) View() string {
	humor, fala := m.reacao()
	painel := estiloPainel.Render(m.conteudo() + "\n\n" + estiloFala.Render("“"+fala+"”"))

	livre := m.largura - lipgloss.Width(painel) - espacoEntre
	arte := personagem.Desenhar(humor, m.piscando(), m.segundos(), livre, m.altura)
	if arte == "" {
		return painel
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, painel, estiloArte.Render(arte))
}

func (m modelo) conteudo() string {
	switch m.atual {
	case telaPlay:
		return pagina("Play", "O motor de carga ainda não foi\nconstruído.")
	case telaHistorico:
		return pagina("Histórico", "Nenhum teste executado ainda.")
	case telaConfig:
		return pagina("Config", "As opções do teste vão\naparecer aqui.")
	case telaExpressoes:
		return estiloTitulo.Render(m.galeria.String()) + "\n\nQuando: " + m.galeria.Situacao() +
			"\n\n" + estiloAjuda.Render("←/→ trocar · esc voltar")
	default:
		return m.listaDeItens()
	}
}

func (m modelo) listaDeItens() string {
	var b strings.Builder
	b.WriteString(estiloTitulo.Render("Herbus · Teste de Carga") + "\n\n")
	for i, it := range itens {
		if i == m.cursor {
			b.WriteString(estiloSelecionado.Render("> "+it.titulo) + "\n")
		} else {
			b.WriteString("  " + it.titulo + "\n")
		}
	}
	b.WriteString("\n" + estiloAjuda.Render("↑/↓ navegar · enter escolher\ne expressões"))
	return b.String()
}

func pagina(titulo, texto string) string {
	return estiloTitulo.Render(titulo) + "\n\n" + texto + "\n\n" + estiloAjuda.Render("esc voltar")
}
