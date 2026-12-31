package menu

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/carga"
	"herbus/internal/personagem"
)

var (
	cima     = tea.KeyMsg{Type: tea.KeyUp}
	baixo    = tea.KeyMsg{Type: tea.KeyDown}
	direita  = tea.KeyMsg{Type: tea.KeyRight}
	esquerda = tea.KeyMsg{Type: tea.KeyLeft}
	enter    = tea.KeyMsg{Type: tea.KeyEnter}
	esc      = tea.KeyMsg{Type: tea.KeyEsc}
)

// enviar simula uma sequência de eventos, sem precisar de terminal.
func enviar(m modelo, msgs ...tea.Msg) (modelo, tea.Cmd) {
	if m.listarTestes == nil {
		m.listarTestes = func() ([]carga.Registro, error) { return nil, nil }
	}
	var cmd tea.Cmd
	for _, msg := range msgs {
		var novo tea.Model
		novo, cmd = m.Update(msg)
		m = novo.(modelo)
	}
	return m, cmd
}

func TestNavegacao(t *testing.T) {
	casos := []struct {
		nome   string
		teclas []tea.Msg
		quer   tela
	}{
		{"play", []tea.Msg{enter}, telaRequisicoes},
		{"historico", []tea.Msg{baixo, enter}, telaHistorico},
		{"config", []tea.Msg{baixo, baixo, enter}, telaConfig},
		{"esc volta", []tea.Msg{enter, esc}, telaMenu},
		{"cursor da a volta", []tea.Msg{cima, baixo, enter}, telaRequisicoes},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m, cmd := enviar(modelo{}, c.teclas...)
			if m.atual != c.quer {
				t.Errorf("tela = %v, quer %v", m.atual, c.quer)
			}
			if cmd != nil {
				t.Error("não deveria encerrar")
			}
		})
	}
}

func TestExitEncerra(t *testing.T) {
	_, cmd := enviar(modelo{}, cima, enter)
	if cmd == nil {
		t.Fatal("Exit deveria encerrar o programa")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("Exit deveria devolver tea.Quit")
	}
}

func TestReacoes(t *testing.T) {
	m, _ := enviar(modelo{}, cima) // cursor no Exit
	if h, _ := m.reacao(); h != personagem.Triste {
		t.Errorf("no Exit: %v, quer Triste", h)
	}

	for range quadrosSono {
		m, _ = enviar(m, quadroMsg{})
	}
	if h, _ := m.reacao(); h != personagem.Dormindo {
		t.Errorf("sem teclas: %v, quer Dormindo", h)
	}

	m, _ = enviar(m, baixo) // qualquer tecla acorda, e o cursor vai ao Play
	if h, _ := m.reacao(); h != personagem.Assustada {
		t.Errorf("ao acordar: %v, quer Assustada", h)
	}
	m = esperar(m, quadrosMomento)
	if h, _ := m.reacao(); h != personagem.Focada {
		t.Errorf("no Play: %v, quer Focada", h)
	}
}

func TestGaleriaPassaPorTodas(t *testing.T) {
	m, _ := enviar(modelo{}, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	vistas := map[personagem.Humor]bool{}
	for range 8 {
		h, _ := m.reacao()
		vistas[h] = true
		m, _ = enviar(m, direita)
	}
	if len(vistas) != 8 || m.galeria != personagem.Neutra {
		t.Errorf("viu %d expressões e terminou em %v", len(vistas), m.galeria)
	}
}

func TestCabeloBalancaSozinho(t *testing.T) {
	m, _ := enviar(modelo{}, tea.WindowSizeMsg{Width: 150, Height: 16})
	antes := m.View()
	m, cmd := enviar(m, quadroMsg{})
	if m.View() == antes {
		t.Error("um quadro depois, o desenho deveria ter mudado")
	}
	if cmd == nil {
		t.Error("cada quadro deveria agendar o próximo, senão a animação para")
	}
}

func TestPersonagemSeAdaptaAoTerminal(t *testing.T) {
	soPainel := larguraNormal + borda
	casos := []struct {
		nome            string
		largura, altura int
		aparece         bool
	}{
		{"tela cheia", 200, 60, true},
		{"grande", 120, 45, true},
		{"padrao", 80, 24, true},
		{"painel do vscode", 150, 16, true},
		{"minimo", 70, 13, true},
		{"estreito", 50, 24, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m, _ := enviar(modelo{}, tea.WindowSizeMsg{Width: c.largura, Height: c.altura})
			w, h := lipgloss.Size(m.View())
			if w > c.largura || h > c.altura {
				t.Errorf("tela %dx%d não cabe em %dx%d", w, h, c.largura, c.altura)
			}
			if aparece := w > soPainel; aparece != c.aparece {
				t.Errorf("personagem aparece = %v, quer %v", aparece, c.aparece)
			}
		})
	}
}

func TestEscFechaSoNoMenu(t *testing.T) {
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	fecha := func(cmd tea.Cmd) bool {
		if cmd == nil {
			return false
		}
		_, sim := cmd().(tea.QuitMsg)
		return sim
	}
	if _, cmd := enviar(modelo{}, esc); !fecha(cmd) {
		t.Error("no menu, esc deveria fechar o programa")
	}
	m, _ := enviar(modelo{}, baixo, enter) // abre o Histórico
	if m, cmd := enviar(m, esc); fecha(cmd) || m.atual != telaMenu {
		t.Errorf("em outra tela, esc deveria só voltar ao menu; tela %v", m.atual)
	}
}
