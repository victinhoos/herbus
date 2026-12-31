package menu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/letreiro"
	"herbus/internal/personagem"
	"herbus/internal/requisicao"
)

// Os campos do formulário, na ordem em que aparecem. O último é o botão.
const (
	campoNome = iota
	campoMetodo
	campoURL
	campoCabecalhos
	campoCorpo
	botaoSalvar
	totalCampos
)

const (
	larguraDoRotulo       = 11 // nome do campo e o espaço depois dele
	larguraMinimaDoCartao = 16
	larguraDaSeta         = 2
)

// As linhas da tela Requisições, de cima para baixo.
const (
	linhaCartoes = iota // as já criadas, lado a lado
	linhaCriar
	linhaSair
	totalLinhas
)

// requisicoes é o estado das três telas do Play: lista, formulário e detalhes.
type requisicoes struct {
	lista       []requisicao.Requisicao
	salvarLista func([]requisicao.Requisicao) error

	linha     int  // linha selecionada na tela Requisições
	escolhida int  // cartão selecionado, um índice de lista
	apagando  bool // esperando a confirmação

	campos [totalCampos]campo // o método e o botão não usam o texto
	metodo int                // índice em requisicao.Metodos
	foco   int
	aviso  string // o que impediu de salvar ou apagar
}

// abrirRequisicoes começa nas já criadas ou, se não houver nenhuma, em criar.
func (m modelo) abrirRequisicoes() modelo {
	m.atual, m.linha = telaRequisicoes, linhaCartoes
	if len(m.lista) == 0 {
		m.linha = linhaCriar
	}
	return m
}

func (m modelo) teclaNaLista(tecla string) modelo {
	total := len(m.lista)
	switch tecla {
	case "up", "k":
		m = m.mudarLinha(-1)
	case "down", "j":
		m = m.mudarLinha(1)
	case "left", "h":
		if m.linha == linhaCartoes {
			m.escolhida = (m.escolhida - 1 + total) % total
		}
	case "right", "l":
		if m.linha == linhaCartoes {
			m.escolhida = (m.escolhida + 1) % total
		}
	case "enter":
		switch m.linha {
		case linhaCartoes:
			m.atual = telaDetalhes
		case linhaCriar:
			return m.abrirFormulario(requisicao.Requisicao{Metodo: requisicao.Metodos[0]})
		case linhaSair:
			m.atual = telaMenu
		}
	}
	return m
}

// mudarLinha sobe ou desce, pulando os cartões quando não há nenhum.
func (m modelo) mudarLinha(passo int) modelo {
	m.linha = (m.linha + passo + totalLinhas) % totalLinhas
	if m.linha == linhaCartoes && len(m.lista) == 0 {
		return m.mudarLinha(passo)
	}
	return m
}

func (m modelo) teclaNosDetalhes(tecla string) modelo {
	confirmado := m.apagando
	m.apagando, m.aviso = false, ""
	switch tecla {
	case "e", "enter":
		if !confirmado {
			return m.abrirFormulario(m.lista[m.escolhida])
		}
	case "x":
		if !confirmado {
			m.apagando = true
			return m
		}
		i := m.escolhida
		return m.guardar(slices.Delete(slices.Clone(m.lista), i, i+1), max(0, i-1))
	}
	return m
}

func (m modelo) abrirFormulario(r requisicao.Requisicao) modelo {
	var corpo bytes.Buffer
	if json.Compact(&corpo, r.Corpo) != nil {
		corpo.Reset() // sem corpo
	}
	m.campos = [totalCampos]campo{
		campoNome:       novoCampo(r.Nome),
		campoURL:        novoCampo(r.URL),
		campoCabecalhos: novoCampo(requisicao.EscreverCabecalhos(r.Cabecalhos)),
		campoCorpo:      novoCampo(corpo.String()),
	}
	m.metodo = max(0, slices.Index(requisicao.Metodos, r.Metodo))
	m.atual, m.foco, m.aviso = telaFormulario, campoNome, ""
	return m
}

// teclaNoFormulario recebe a tecla inteira, porque aqui as letras são texto.
func (m modelo) teclaNoFormulario(msg tea.KeyMsg) modelo {
	m.aviso = ""
	switch msg.String() {
	case "esc":
		m.atual = telaRequisicoes
		return m
	case "ctrl+s":
		return m.salvarFormulario()
	case "up", "shift+tab":
		m.foco = (m.foco - 1 + totalCampos) % totalCampos
		return m
	case "down", "tab":
		m.foco = (m.foco + 1) % totalCampos
		return m
	case "enter":
		if m.foco == botaoSalvar {
			return m.salvarFormulario()
		}
		m.foco++
		return m
	}
	switch m.foco {
	case botaoSalvar:
	case campoMetodo:
		total := len(requisicao.Metodos)
		switch msg.Type {
		case tea.KeyRight:
			m.metodo = (m.metodo + 1) % total
		case tea.KeyLeft:
			m.metodo = (m.metodo - 1 + total) % total
		}
	default:
		m.campos[m.foco] = m.campos[m.foco].tecla(msg)
	}
	return m
}

// criando diz se o formulário é de uma requisição nova, e não de uma edição.
func (m modelo) criando() bool { return m.linha == linhaCriar }

func (m modelo) salvarFormulario() modelo {
	r := requisicao.Requisicao{
		Nome:   strings.TrimSpace(m.campos[campoNome].texto),
		Metodo: requisicao.Metodos[m.metodo],
		URL:    strings.TrimSpace(m.campos[campoURL].texto),
		Corpo:  json.RawMessage(strings.TrimSpace(m.campos[campoCorpo].texto)),
	}
	var err error
	if r.Cabecalhos, err = requisicao.LerCabecalhos(m.campos[campoCabecalhos].texto); err == nil {
		err = r.Validar()
	}
	if err != nil {
		m.aviso = err.Error()
		return m
	}
	for i, outra := range m.lista {
		if outra.Nome == r.Nome && (m.criando() || i != m.escolhida) {
			m.aviso = "Esse nome já existe."
			return m
		}
	}
	// A lista é sempre copiada, porque a transição ainda desenha a antiga.
	nova := slices.Clone(m.lista)
	if m.criando() {
		return m.guardar(append(nova, r), len(nova))
	}
	nova[m.escolhida] = r
	return m.guardar(nova, m.escolhida)
}

// guardar salva a lista e volta para ela. Se não der, fica na mesma tela, para o
// usuário não perder o que escreveu.
func (m modelo) guardar(lista []requisicao.Requisicao, escolhida int) modelo {
	if err := m.salvarLista(lista); err != nil {
		m.aviso = "Não consegui salvar isso..."
		return m
	}
	m.lista, m.escolhida = lista, escolhida
	return m.abrirRequisicoes()
}

// verLista mostra as já criadas lado a lado e, embaixo, criar e sair.
func (m modelo) verLista(t tema) string {
	opcao := func(linha int, titulo string) string {
		if m.linha == linha {
			return t.destacar("> " + titulo)
		}
		return "  " + titulo
	}
	return m.verCartoes(t) + "\n" + opcao(linhaCriar, "Criar nova") + "\n" + opcao(linhaSair, "Sair")
}

// verCartoes mostra os cartões que cabem em volta do escolhido. As setas avisam que
// há mais para aquele lado.
func (m modelo) verCartoes(t tema) string {
	if len(m.lista) == 0 {
		return t.apagar("Nenhuma criada ainda.")
	}
	espaco := m.larguraDoTexto() - 2*larguraDaSeta
	cabem := max(1, espaco/larguraMinimaDoCartao)
	largura := espaco / cabem
	inicio := max(0, min(m.escolhida-cabem/2, len(m.lista)-cabem))
	fim := min(len(m.lista), inicio+cabem)

	seta := func(desenho string, tem bool) string {
		if !tem {
			desenho = ""
		}
		return t.apagar(fmt.Sprintf("%-*s", larguraDaSeta, desenho))
	}
	partes := []string{seta("‹", inicio > 0)}
	for i := inicio; i < fim; i++ {
		partes = append(partes, m.verCartao(t, i, largura))
	}
	partes = append(partes, seta(" ›", fim < len(m.lista)))
	return lipgloss.JoinHorizontal(lipgloss.Center, partes...)
}

func (m modelo) verCartao(t tema, i, largura int) string {
	r := m.lista[i]
	dentro := largura - borda - 2 // um espaço de cada lado
	metodo, nome := cortar(r.Metodo, dentro), cortar(r.Nome, dentro)
	contorno, cor := lipgloss.RoundedBorder(), t.apagada
	if i == m.escolhida && m.linha == linhaCartoes {
		contorno, cor = lipgloss.ThickBorder(), t.destaque
		metodo, nome = t.destacar(metodo), t.destacar(nome)
	}
	return lipgloss.NewStyle().
		Border(contorno).
		BorderForeground(cor).
		Padding(0, 1).
		Width(largura - borda).
		Render(metodo + "\n" + nome)
}

func (m modelo) verDetalhes(t tema) string {
	r := m.lista[m.escolhida]
	corpo := "sem corpo"
	if len(r.Corpo) > 0 {
		corpo = "com corpo"
	}
	largura := m.larguraDoTexto()
	// Os cabeçalhos aparecem só em número, porque podem ter senhas.
	return cortar(r.Nome, largura) + "\n" +
		t.destacar(cortar(r.Metodo+" "+r.URL, largura)) + "\n" +
		t.apagar(fmt.Sprintf("%d cabeçalho(s), %s", len(r.Cabecalhos), corpo)) + "\n" +
		"Falta construir o teste."
}

// tituloDoFormulario repete o nome enquanto ele é digitado.
func (m modelo) tituloDoFormulario() string {
	nome := strings.TrimSpace(m.campos[campoNome].texto)
	switch {
	case nome == "" && m.criando():
		nome = "Nova"
	case nome == "":
		nome = "Editar"
	}
	largura := m.larguraDoTexto()
	if m.fonteGrande() && letreiro.Conhece(nome) {
		if grande := m.escrever(nome); lipgloss.Width(grande) <= largura {
			return grande
		}
	}
	if m.foco == campoNome {
		nome = cortarInicio(nome, largura) // quem digita olha para o fim
	} else {
		nome = cortar(nome, largura)
	}
	if m.fonteGrande() {
		nome = "\n" + nome // ocupa as mesmas duas linhas, para os campos não pularem
	}
	return nome
}

func (m modelo) verFormulario(t tema) string {
	rotulos := [totalCampos]struct{ nome, exemplo string }{
		campoNome:       {"Nome", "Criar usuário"},
		campoMetodo:     {"Método", ""},
		campoURL:        {"URL", "http://localhost:8080/usuarios"},
		campoCabecalhos: {"Cabeçalhos", "Accept: text/html | X-Id: 1"},
		campoCorpo:      {"Corpo", `{"nome": "Ana"}`},
	}
	largura := m.larguraDoTexto() - larguraDoRotulo
	var linhas []string
	for i, r := range rotulos {
		ativo := i == m.foco
		var valor string
		switch i {
		case botaoSalvar:
			if ativo {
				linhas = append(linhas, t.destacar("> Salvar"))
			} else {
				linhas = append(linhas, "  Salvar")
			}
			continue
		case campoMetodo:
			valor = requisicao.Metodos[m.metodo]
			if ativo {
				valor = t.destacar("< " + valor + " >")
			}
		default:
			valor = m.campos[i].ver(t, largura, ativo, r.exemplo)
		}
		rotulo := fmt.Sprintf("%-*s", larguraDoRotulo, r.nome)
		if ativo {
			rotulo = t.destacar(rotulo)
		} else {
			rotulo = t.apagar(rotulo)
		}
		linhas = append(linhas, rotulo+valor)
	}
	return strings.Join(linhas, "\n")
}

// reacaoNasRequisicoes comenta o que falta ou o próximo passo.
func (m modelo) reacaoNasRequisicoes() (personagem.Humor, string) {
	switch {
	case m.aviso != "":
		return personagem.Preocupada, m.aviso
	case m.apagando:
		return personagem.Assustada, "Apagar? Aperte x de novo."
	case m.atual == telaFormulario:
		return personagem.Focada, "Como é essa chamada?"
	case m.atual == telaDetalhes:
		return personagem.Focada, "É essa que vamos testar?"
	case m.linha == linhaSair:
		return personagem.Neutra, "Voltar para o menu?"
	case len(m.lista) == 0:
		return personagem.Neutra, "Crie a primeira!"
	case m.linha == linhaCriar:
		return personagem.Neutra, "Uma nova? Boa!"
	default:
		return personagem.Focada, "Qual vamos testar?"
	}
}
