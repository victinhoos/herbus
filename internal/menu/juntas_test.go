package menu

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/carga"
)

var (
	altEnter   = tea.KeyMsg{Type: tea.KeyEnter, Alt: true}
	altDireita = tea.KeyMsg{Type: tea.KeyRight, Alt: true}
	espaco     = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
)

func tresRequisicoes() (modelo, *carga.Plano) {
	com, _, pedido := nosDetalhes("http://localhost")
	m := comRequisicoes(nil, "A", "B", "C")
	m.ensaio, m.largura, m.altura = com.ensaio, 150, 30
	return m, pedido
}

func TestTestarVariasJuntas(t *testing.T) {
	m, pedido := tresRequisicoes()
	m, _ = enviar(m, altEnter, direita, direita, espaco) // A e C
	if !slices.Equal(m.marcadas, []string{"A", "C"}) || strings.Count(m.verLista(temas[0]), "✓") != 2 {
		t.Fatalf("marcadas = %v\n%s", m.marcadas, m.verLista(temas[0]))
	}
	m, _ = enviar(m, enter)
	if tela := m.verDetalhes(temas[0]); !strings.Contains(tela, "GET A + GET C") || !strings.Contains(tela, "2000 no total") {
		t.Errorf("detalhes:\n%s", tela)
	}
	if n, _ := enviar(m, letras("x"), letras("x")); len(n.lista) != 3 || n.aviso == "" {
		t.Error("x não deveria apagar com várias juntas")
	}
	m.noTeste = botaoIniciar
	m, _ = enviar(m, enter)
	if m.atual != telaTeste || len(pedido.Chamadas) != 2 || pedido.Chamadas[1].Requisicao.Nome != "C" {
		t.Errorf("tela %v, aviso %q, pedido %+v", m.atual, m.aviso, pedido)
	}
}

func TestMarcarEDesmarcar(t *testing.T) {
	m, _ := tresRequisicoes()
	if m, _ := enviar(m, altDireita, altDireita); len(m.marcadas) != 3 || m.escolhida != 2 {
		t.Errorf("alt+→ duas vezes: %v, no %d", m.marcadas, m.escolhida)
	}
	if m, _ := enviar(m, espaco, espaco); len(m.marcadas) != 0 {
		t.Errorf("marcar de novo deveria desmarcar: %v", m.marcadas)
	}
	// Com uma só marcada, enter abre a do cursor.
	if m, _ := enviar(m, espaco, direita, enter); m.emGrupo() || m.alvos()[0].Nome != "B" {
		t.Errorf("alvos = %+v", m.alvos())
	}
	if m, _ := enviar(m, baixo, espaco); len(m.marcadas) != 0 || !m.comentando() {
		t.Error("fora dos cartões, deveria explicar em vez de marcar")
	}
}

// Uma das juntas fora do computador já pede a confirmação.
func TestJuntasComUmaDeForaPedemConfirmacao(t *testing.T) {
	m, _ := tresRequisicoes()
	m.lista[1].URL = "http://exemplo.com"
	m.valores[linhaTamanho] = 10
	m, _ = enviar(m, altDireita, enter)
	m.noTeste = botaoIniciar
	if m, _ = enviar(m, enter); !m.confirmando || m.atual != telaDetalhes {
		t.Errorf("tela %v, aviso %q", m.atual, m.aviso)
	}
}

func TestApagarTiraAMarca(t *testing.T) {
	m, _ := tresRequisicoes()
	m, _ = enviar(m, espaco, enter, letras("x"), letras("x"))
	if len(m.lista) != 2 || len(m.marcadas) != 0 {
		t.Errorf("sobraram %d requisições e as marcas %v", len(m.lista), m.marcadas)
	}
}
