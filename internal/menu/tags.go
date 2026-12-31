package menu

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/requisicao"
)

const linhasDeTags = 6 // tags visíveis de cada vez

// listaDeTags é o estado da tela que mostra as tags.
type listaDeTags struct {
	tagEscolhida int
	voltarPara   tela // de onde ela foi aberta
}

// tags são as do arquivo, primeiro, e depois as prontas que ele não substitui.
func (m modelo) tags() []requisicao.Tag {
	var todas []requisicao.Tag
	campos := m.dados.Campos()
	for _, campo := range campos {
		todas = append(todas, requisicao.Tag{Nome: "@" + campo, Descricao: "do seu arquivo"})
	}
	for _, t := range requisicao.Tags {
		if !slices.Contains(campos, t.Nome[1:]) {
			todas = append(todas, t)
		}
	}
	return todas
}

func (m modelo) abrirTags() modelo {
	m.voltarPara, m.atual = m.atual, telaTags
	m.tagEscolhida, m.importou = 0, false
	return m
}

// teclaNasTags volta para onde a lista foi aberta. Vindo do formulário, enter escreve a
// tag no campo.
func (m modelo) teclaNasTags(tecla string) modelo {
	total := len(m.tags())
	switch tecla {
	case "up", "k":
		m.tagEscolhida = (m.tagEscolhida - 1 + total) % total
	case "down", "j":
		m.tagEscolhida = (m.tagEscolhida + 1) % total
	case "enter":
		if m.escreveTag() {
			tag := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(m.tags()[m.tagEscolhida].Nome)}
			m.campos[m.foco] = m.campos[m.foco].tecla(tag)
		}
		m.atual = m.voltarPara
	case "esc", "q", "t", "ctrl+t":
		m.atual = m.voltarPara
	}
	return m
}

// escreveTag diz se há um campo esperando a tag.
func (m modelo) escreveTag() bool {
	return m.voltarPara == telaFormulario && (m.foco == campoURL || m.foco == campoCabecalhos || m.foco == campoCorpo)
}

func (m modelo) verTags(t tema) string {
	tags, largura := m.tags(), m.larguraDoTexto()
	inicio := max(0, min(m.tagEscolhida-linhasDeTags/2, len(tags)-linhasDeTags))
	var linhas []string
	for i := inicio; i < min(len(tags), inicio+linhasDeTags); i++ {
		nome := fmt.Sprintf("%-11s", cortar(tags[i].Nome, largura/2))
		descricao := cortar(tags[i].Descricao, largura-len([]rune(nome))-2)
		if i == m.tagEscolhida {
			linhas = append(linhas, t.destacar("> "+nome)+descricao)
		} else {
			linhas = append(linhas, "  "+nome+t.apagar(descricao))
		}
	}
	return strings.Join(linhas, "\n")
}
