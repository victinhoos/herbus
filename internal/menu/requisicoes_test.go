package menu

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/config"
	"herbus/internal/letreiro"
	"herbus/internal/requisicao"
)

func letras(texto string) tea.Msg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(texto)} }

func comRequisicoes(erro error, nomes ...string) modelo {
	var m modelo
	m.salvarLista = func([]requisicao.Requisicao) error { return erro }
	for _, n := range nomes {
		m.lista = append(m.lista, requisicao.Requisicao{Nome: n, Metodo: "GET", URL: "http://localhost"})
	}
	m, _ = enviar(m, enter) // abre o Play
	return m
}

func TestCriarRequisicao(t *testing.T) {
	m := comRequisicoes(nil)
	m, _ = enviar(m, enter, letras("jq"), letras("ek"), enter, direita, enter, // j, q, e, k são texto aqui
		letras("http://localhost:8080"), enter, letras("X-Id: 1"), enter, letras("{\n\"a\": 1}"), enter, enter, enter)
	if m.atual != telaRequisicoes || len(m.lista) != 1 {
		t.Fatalf("tela %v, lista %+v, aviso %q", m.atual, m.lista, m.aviso)
	}
	r := m.lista[0]
	if r.Nome != "jqek" || r.Metodo != "POST" || r.URL != "http://localhost:8080" || r.Cabecalhos["X-Id"] != "1" || string(r.Corpo) != `{ "a": 1}` {
		t.Errorf("salvou %+v, corpo %s", r, r.Corpo)
	}
}

func TestFormularioRecusa(t *testing.T) {
	ctrlS := tea.KeyMsg{Type: tea.KeyCtrlS}
	casos := []struct {
		nome   string
		erro   error
		teclas []tea.Msg
	}{
		{"vazio", nil, []tea.Msg{ctrlS}},
		{"nome repetido", nil, []tea.Msg{letras("Login"), baixo, baixo, letras("http://localhost"), ctrlS}},
		{"disco cheio", errors.New("disco cheio"), []tea.Msg{letras("Novo"), baixo, baixo, letras("http://localhost"), ctrlS}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := comRequisicoes(c.erro, "Login")
			m, _ = enviar(m, append([]tea.Msg{baixo, enter}, c.teclas...)...)
			if m.atual != telaFormulario || m.aviso == "" || len(m.lista) != 1 {
				t.Errorf("tela %v, aviso %q, %d na lista", m.atual, m.aviso, len(m.lista))
			}
		})
	}
}

func TestEditarRequisicao(t *testing.T) {
	m := comRequisicoes(nil, "A", "B")
	antiga := m.lista
	m, _ = enviar(m, direita, enter, letras("e"), letras("2"), tea.KeyMsg{Type: tea.KeyCtrlS})
	if len(m.lista) != 2 || m.lista[1].Nome != "B2" {
		t.Errorf("lista = %+v", m.lista)
	}
	if antiga[1].Nome != "B" {
		t.Error("a lista antiga não deveria mudar, porque a transição ainda a desenha")
	}
}

func TestApagarPedeConfirmacao(t *testing.T) {
	m := comRequisicoes(nil, "A", "B")
	m, _ = enviar(m, enter, letras("x"), baixo, letras("x")) // outra tecla cancela
	if len(m.lista) != 2 {
		t.Fatal("apagou sem confirmar")
	}
	m, _ = enviar(m, letras("x"))
	if len(m.lista) != 1 || m.lista[0].Nome != "B" || m.atual != telaRequisicoes {
		t.Errorf("tela %v, lista %+v", m.atual, m.lista)
	}
}

func TestCartoesNaHorizontal(t *testing.T) {
	m := comRequisicoes(nil, "A", "B", "C")
	if m, _ := enviar(m, direita, direita); m.escolhida != 2 || m.linha != linhaCartoes {
		t.Errorf("→ → parou no cartão %d, linha %d", m.escolhida, m.linha)
	}
	if m, _ := enviar(m, direita, direita, direita); m.escolhida != 0 {
		t.Errorf("depois do último deveria voltar ao primeiro, parou em %d", m.escolhida)
	}
	if m, _ := enviar(m, baixo, enter); m.atual != telaFormulario || !m.criando() {
		t.Errorf("↓ enter deveria abrir uma nova, abriu a tela %v", m.atual)
	}
	if m, _ := enviar(m, baixo, baixo, baixo, enter); m.atual != telaMenu {
		t.Errorf("↓ ↓ ↓ enter deveria sair, abriu a tela %v", m.atual)
	}

	vazia := comRequisicoes(nil)
	vazia, _ = enviar(vazia, direita, baixo, baixo, baixo)
	if vazia.linha != linhaCriar {
		t.Errorf("sem cartões, ↓ ↓ ↓ deveria voltar para criar, parou em %d", vazia.linha)
	}
}

func TestCampo(t *testing.T) {
	c := novoCampo("maçã")
	for _, k := range []tea.KeyType{tea.KeyLeft, tea.KeyBackspace, tea.KeyHome, tea.KeyDelete, tea.KeyDelete, tea.KeyEnd, tea.KeyDelete} {
		c = c.tecla(tea.KeyMsg{Type: k})
	}
	if c.texto != "ã" || c.cursor != 1 {
		t.Errorf("campo = %+v", c)
	}
}

func TestTituloAcompanhaONome(t *testing.T) {
	m := comRequisicoes(nil)
	m, _ = enviar(m, tea.WindowSizeMsg{Width: 150, Height: 26}, enter)
	if titulo := m.tituloDoFormulario(); titulo != "Nova" {
		t.Errorf("sem nome, título = %q", titulo)
	}
	for _, passo := range []struct{ digita, quer string }{{"L", "L"}, {"o", "Lo"}, {"gin", "Login"}} {
		if m, _ = enviar(m, letras(passo.digita)); m.tituloDoFormulario() != passo.quer {
			t.Errorf("título = %q, quer %q", m.tituloDoFormulario(), passo.quer)
		}
	}

	m.cfg = config.Config{FonteGrande: true}
	if titulo := m.tituloDoFormulario(); titulo != letreiro.Escrever("Login") {
		t.Errorf("na fonte grande, título:\n%s", titulo)
	}
	// Comprido demais ou com letras sem desenho: volta para a fonte normal.
	for _, resto := range []string{" 日本", strings.Repeat(" muito longo", 9) + " fim"} {
		longo, _ := enviar(m, letras(resto))
		titulo := longo.tituloDoFormulario()
		if !strings.HasSuffix(titulo, resto[len(resto)-3:]) || lipgloss.Height(titulo) != 2 || lipgloss.Width(titulo) > longo.larguraDoTexto() {
			t.Errorf("título = %q", titulo)
		}
	}
}
