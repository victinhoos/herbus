// Package menu é o adaptador de entrada interativo: menu à esquerda, arte à direita.
//
// O Bubble Tea segue a arquitetura Elm, com três peças:
//   - modelo: o estado da tela
//   - Update: recebe um evento (tecla, resize) e devolve o novo estado
//   - View:   transforma o estado em texto (fica em view.go)
//
// A tela Config fica em config.go, as cores em tema.go, o nome HERBUS em logo.go
// e as transições em transicao.go. As telas do Play ficam em requisicoes.go,
// importar.go, anexos.go, tags.go, juntas.go e teste.go. O Histórico fica em historico.go e grafico.go.
package menu

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/carga"
	"herbus/internal/config"
	"herbus/internal/personagem"
	"herbus/internal/requisicao"
)

// A animação avança um quadro a cada intervalo.
const (
	intervalo      = 50 * time.Millisecond
	quadrosPiscar  = int(4 * time.Second / intervalo)        // tempo entre as piscadas
	quadrosFechado = int(200 * time.Millisecond / intervalo) // olhos fechados em cada uma
)

// tela indica o que está sendo mostrado no painel da esquerda.
type tela int

const (
	telaMenu        tela = iota
	telaRequisicoes      // lista das requisições salvas
	telaFormulario       // criar ou editar uma
	telaDetalhes         // a escolhida, com o tamanho e o tempo do teste
	telaImportar         // requisições prontas ou valores para as tags
	telaTags             // lista das tags
	telaTeste            // andamento e resultado
	telaHistorico        // testes salvos
	telaAnalise          // os números e os gráficos de um deles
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
	{"Play", telaRequisicoes, personagem.Focada, "Bora testar essa API?"},
	{"Histórico", telaHistorico, personagem.Neutra, "Quer rever os testes?"},
	{"Config", telaConfig, personagem.Feliz, "Vamos mudar o visual?"},
	{"Exit", telaSair, personagem.Triste, "Já vai embora?"},
}

type modelo struct {
	atual   tela
	cursor  int // índice do item selecionado em itens
	largura int // tamanho do terminal, informado pelo Bubble Tea
	altura  int

	cfg          config.Config
	opcao        int                       // opção selecionada em telaConfig
	salvar       func(config.Config) error // o main decide onde a configuração fica
	erroAoSalvar error

	galeria     personagem.Humor // expressão exibida em telaExpressoes
	quadro      int              // quadro atual da animação
	ultimaTecla int              // quadro em que a última tecla foi apertada
	requisicoes
	ensaio
	importacao
	anexacao
	listaDeTags
	transicoes
	momento
	historico
}

// quadroMsg avisa que é hora de avançar a animação.
type quadroMsg struct{}

func proximoQuadro() tea.Cmd {
	return tea.Tick(intervalo, func(time.Time) tea.Msg { return quadroMsg{} })
}

// Dados é o que o menu recebe de fora. As funções são chamadas a cada mudança, e o
// menu não sabe onde elas guardam as coisas.
type Dados struct {
	Config            config.Config
	SalvarConfig      func(config.Config) error
	Requisicoes       []requisicao.Requisicao
	SalvarRequisicoes func([]requisicao.Requisicao) error
	IniciarTeste      func(carga.Plano) (Teste, error)
	ListarTestes      func() ([]carga.Registro, error)
	LerTeste          func(arquivo string) (carga.Analise, error)
	EhExemplo         func(requisicao.Requisicao) bool // a que vem pronta não recebe arquivos
	LerDados          func(arquivo string) (requisicao.Dados, error)
	LerRequisicoes    func(arquivo string) ([]requisicao.Requisicao, error) // nil se for de dados
	LerAnexos         func(arquivos map[string]string) ([]requisicao.Anexo, error)
	ListarPasta       func(pasta string) ([]requisicao.Item, error) // só o que dá para importar
	ListarArquivos    func(pasta string) ([]requisicao.Item, error) // todos, para anexar
	PastaInicial      string                                        // onde a busca de arquivos começa
}

// Executar abre o menu e só retorna quando o usuário sai.
func Executar(d Dados) error {
	inicial := modelo{cfg: d.Config, salvar: d.SalvarConfig}
	inicial.lista, inicial.salvarLista = d.Requisicoes, d.SalvarRequisicoes
	inicial.iniciar, inicial.valores = d.IniciarTeste, valoresIniciais
	inicial.ehExemplo, inicial.lerLista = d.EhExemplo, d.LerRequisicoes
	inicial.lerDados, inicial.listarPasta, inicial.pastaInicial = d.LerDados, d.ListarPasta, d.PastaInicial
	inicial.lerAnexos, inicial.listarArquivos = d.LerAnexos, d.ListarArquivos
	inicial.listarTestes, inicial.lerTeste = d.ListarTestes, d.LerTeste
	final, err := tea.NewProgram(inicial, tea.WithAltScreen()).Run()
	if err != nil {
		return fmt.Errorf("abrir o menu: %w", err)
	}
	final.(modelo).encerrar()
	if err := final.(modelo).erroAoSalvar; err != nil {
		return fmt.Errorf("salvar a configuração: %w", err)
	}
	return nil
}

// Init dispara o primeiro quadro. Depois, cada quadro agenda o seguinte.
func (m modelo) Init() tea.Cmd { return proximoQuadro() }

// Update trata um evento por vez e anima o que ele mudou.
func (m modelo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	novo, cmd := m.tratar(msg)
	if _, tecla := msg.(tea.KeyMsg); tecla && m.dormindo() {
		novo = novo.acordar()
	}
	return novo.animar(m), cmd
}

// tratar aplica o evento. Como m é uma cópia, alteramos e devolvemos.
func (m modelo) tratar(msg tea.Msg) (modelo, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.largura, m.altura = msg.Width, msg.Height
	case analiseMsg:
		return m.receberAnalise(msg), nil
	case quadroMsg:
		m.quadro++
		if m.atual == telaTeste {
			m = m.acompanharTeste()
		}
		return m, proximoQuadro()
	case tea.KeyMsg:
		m.ultimaTecla = m.quadro
		m.momento = momento{}
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.atual == telaFormulario {
			return m.teclaNoFormulario(msg), nil
		}
		if m.atual == telaImportar {
			return m.teclaNoImportar(msg), nil
		}
		// Daqui em diante as letras são atalhos, e o Caps Lock não pode desligá-los.
		tecla := strings.ToLower(msg.String())
		if m.atual == telaTags {
			return m.teclaNasTags(tecla), nil
		}
		if m.atual == telaDetalhes {
			return m.teclaNosDetalhes(tecla), nil
		}
		if m.atual == telaTeste {
			return m.teclaNoTeste(tecla)
		}
		if m.atual == telaAnalise {
			return m.teclaNaAnalise(tecla)
		}
		if m.atual == telaMenu {
			return m.teclaNoMenu(tecla)
		}
		return m.teclaNaTela(tecla)
	}
	return m, nil
}

func (m modelo) teclaNoMenu(tecla string) (modelo, tea.Cmd) {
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
		if destino == telaRequisicoes {
			return m.abrirRequisicoes(), nil
		}
		if destino == telaHistorico {
			return m.abrirHistorico(), nil
		}
		m.atual = destino
	case "e":
		m.atual = telaExpressoes
	case "esc", "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m modelo) teclaNaTela(tecla string) (modelo, tea.Cmd) {
	if tecla == "esc" || tecla == "backspace" || tecla == "q" {
		m.atual = telaMenu
		return m, nil
	}
	switch m.atual {
	case telaRequisicoes:
		m = m.teclaNaLista(tecla)
	case telaHistorico:
		return m.teclaNoHistorico(tecla)
	case telaConfig:
		m = m.teclaNaConfig(tecla)
	case telaExpressoes:
		m = m.teclaNaGaleria(tecla)
	}
	return m, nil
}

func (m modelo) teclaNaGaleria(tecla string) modelo {
	switch tecla {
	case "right", "l":
		m.galeria = m.galeria.Proximo()
	case "left", "h":
		m.galeria = m.galeria.Anterior()
	}
	return m
}

// reacao decide a expressão e a fala da personagem para o estado atual.
func (m modelo) reacao() (personagem.Humor, string) {
	switch {
	case m.atual == telaExpressoes:
		return m.galeria, m.galeria.Fala()
	case m.atual == telaTeste: // antes do sono, porque um teste longo não pede teclas
		return m.reacaoNoTeste()
	case m.comentando():
		return m.humorDoMomento, m.falaDoMomento
	case m.dormindo():
		return personagem.Dormindo, personagem.Dormindo.Fala()
	case m.semTeclasPor(quadrosTedio):
		return personagem.Preocupada, "Ainda está aí?"
	case m.atual == telaHistorico || m.atual == telaAnalise:
		return m.reacaoNoHistorico()
	case m.atual == telaConfig:
		return m.reacaoNaConfig()
	case m.atual == telaRequisicoes || m.atual == telaFormulario || m.atual == telaDetalhes,
		m.atual == telaImportar || m.atual == telaTags:
		return m.reacaoNasRequisicoes()
	default: // nas outras telas, o cursor continua no item que foi aberto
		it := itens[m.cursor]
		return it.humor, it.fala
	}
}

// piscada fecha os olhos nos últimos quadros de cada ciclo. No primeiro e no último
// deles, a pálpebra está no meio do caminho.
func (m modelo) piscada() float64 {
	switch n := m.quadro%quadrosPiscar - (quadrosPiscar - quadrosFechado); {
	case n < 0:
		return 0
	case n == 0 || n == quadrosFechado-1:
		return 0.5
	}
	return 1
}

// segundos é o tempo de animação, que faz o cabelo balançar.
func (m modelo) segundos() float64 {
	return float64(m.quadro) * intervalo.Seconds()
}
