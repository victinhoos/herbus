// Package menu é o adaptador de entrada interativo: menu à esquerda, arte à direita.
//
// O Bubble Tea segue a arquitetura Elm, com três peças:
//   - modelo: o estado da tela
//   - Update: recebe um evento (tecla, resize) e devolve o novo estado
//   - View:   transforma o estado em texto (fica em view.go)
package menu

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/personagem"
)

// A animação avança um quadro a cada intervalo.
const (
	intervalo     = 100 * time.Millisecond
	quadrosPiscar = 40  // pisca a cada 4 segundos
	quadrosSono   = 300 // dorme após 30 segundos sem teclas
)

// tela indica o que está sendo mostrado no painel da esquerda.
type tela int

const (
	telaMenu tela = iota
	telaPlay
	telaHistorico
	telaConfig
	telaExpressoes // galeria para ver todas as expressões
	telaSair       // não é desenhada: escolher este item encerra o programa
)

type item struct {
	titulo  string
	destino tela
	humor   personagem.Humor // reação quando o cursor está no item
	fala    string
}

var itens = []item{
	{"Play", telaPlay, personagem.Focada, "Bora testar essa API?"},
	{"Histórico", telaHistorico, personagem.Neutra, "Quer rever os testes?"},
	{"Config", telaConfig, personagem.Neutra, "Vamos ajustar o teste."},
	{"Exit", telaSair, personagem.Triste, "Já vai embora?"},
}

type modelo struct {
	atual   tela
	cursor  int // índice do item selecionado em itens
	largura int // tamanho do terminal, informado pelo Bubble Tea
	altura  int

	galeria     personagem.Humor // expressão exibida em telaExpressoes
	quadro      int              // quadro atual da animação
	ultimaTecla int              // quadro em que a última tecla foi apertada
}

// quadroMsg avisa que é hora de avançar a animação.
type quadroMsg struct{}

func proximoQuadro() tea.Cmd {
	return tea.Tick(intervalo, func(time.Time) tea.Msg { return quadroMsg{} })
}

// Executar abre o menu e só retorna quando o usuário sai.
func Executar() error {
	_, err := tea.NewProgram(modelo{}, tea.WithAltScreen()).Run()
	return err
}

// Init dispara o primeiro quadro. Depois, cada quadro agenda o seguinte.
func (m modelo) Init() tea.Cmd { return proximoQuadro() }

// Update trata um evento por vez. Como m é uma cópia, alteramos e devolvemos.
func (m modelo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.largura, m.altura = msg.Width, msg.Height
	case quadroMsg:
		m.quadro++
		return m, proximoQuadro()
	case tea.KeyMsg:
		m.ultimaTecla = m.quadro
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.atual == telaMenu {
			return m.teclaNoMenu(msg.String())
		}
		return m.teclaNaTela(msg.String())
	}
	return m, nil
}

func (m modelo) teclaNoMenu(tecla string) (tea.Model, tea.Cmd) {
	switch tecla {
	case "up", "k":
		// Somar len(itens) evita índice negativo e faz o cursor dar a volta.
		m.cursor = (m.cursor - 1 + len(itens)) % len(itens)
	case "down", "j":
		m.cursor = (m.cursor + 1) % len(itens)
	case "enter":
		destino := itens[m.cursor].destino
		if destino == telaSair {
			return m, tea.Quit
		}
		m.atual = destino
	case "e":
		m.atual = telaExpressoes
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m modelo) teclaNaTela(tecla string) (tea.Model, tea.Cmd) {
	switch tecla {
	case "esc", "backspace", "q":
		m.atual = telaMenu
	case "right", "l":
		if m.atual == telaExpressoes {
			m.galeria = m.galeria.Proximo()
		}
	case "left", "h":
		if m.atual == telaExpressoes {
			m.galeria = m.galeria.Anterior()
		}
	}
	return m, nil
}

// reacao decide a expressão e a fala da personagem para o estado atual.
// Quando o motor de carga existir, o resultado do teste entra aqui.
func (m modelo) reacao() (personagem.Humor, string) {
	switch {
	case m.atual == telaExpressoes:
		return m.galeria, m.galeria.Fala()
	case m.quadro-m.ultimaTecla >= quadrosSono:
		return personagem.Dormindo, personagem.Dormindo.Fala()
	default: // nas outras telas, o cursor continua no item que foi aberto
		it := itens[m.cursor]
		return it.humor, it.fala
	}
}

// piscando fecha os olhos nos dois últimos quadros de cada ciclo.
func (m modelo) piscando() bool {
	return m.quadro%quadrosPiscar >= quadrosPiscar-2
}

// segundos é o tempo de animação, que faz o cabelo balançar.
func (m modelo) segundos() float64 {
	return float64(m.quadro) * intervalo.Seconds()
}
