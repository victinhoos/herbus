package menu

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestEscolherTagNoFormulario(t *testing.T) {
	ctrlT := tea.KeyMsg{Type: tea.KeyCtrlT}
	m := comRequisicoes(nil)
	m, _ = enviar(m, enter, baixo, baixo, letras("http://a/"), ctrlT, baixo, enter, letras("/x"))
	if m.atual != telaFormulario || m.campos[campoURL].texto != "http://a/@email/x" {
		t.Errorf("tela %v, URL %q", m.atual, m.campos[campoURL].texto)
	}
	if m, _ = enviar(m, cima, ctrlT, enter); m.metodo != 0 || m.atual != telaFormulario {
		t.Error("no método não há onde escrever a tag")
	}
}
