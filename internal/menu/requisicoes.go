package menu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/carga"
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
	campoArquivos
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
	linhaImportar
	linhaSair
	totalLinhas
)

// requisicoes é o estado das telas do Play: lista e formulário.
type requisicoes struct {
	lista       []requisicao.Requisicao
	salvarLista func([]requisicao.Requisicao) error

	linha     int      // linha selecionada na tela Requisições
	escolhida int      // cartão selecionado, um índice de lista
	marcadas  []string // nomes das que serão testadas juntas
	apagando  bool     // esperando a confirmação

	campos   [totalCampos]campo // o método e o botão não usam o texto
	metodo   int                // índice em requisicao.Metodos
	comDados string             // arquivo de tags da requisição no formulário
	foco     int
	aviso    string // o que impediu de salvar ou apagar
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
	m.importou = false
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
	case " ", "alt+ ", "alt+enter":
		return m.marcar()
	case "alt+left":
		return m.marcarAndando(-1)
	case "alt+right":
		return m.marcarAndando(1)
	case "i":
		return m.abrirImportar()
	case "t":
		return m.carregarDados().abrirTags()
	case "enter":
		switch m.linha {
		case linhaCartoes:
			return m.abrirDetalhes()
		case linhaCriar:
			return m.abrirFormulario(requisicao.Requisicao{Metodo: requisicao.Metodos[0]})
		case linhaImportar:
			return m.abrirImportar()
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
		campoArquivos:   novoCampo(requisicao.EscreverArquivos(r.Arquivos)),
	}
	m.comDados = r.Dados // o formulário não mexe no arquivo importado
	m.metodo = max(0, slices.Index(requisicao.Metodos, r.Metodo))
	m.atual, m.foco, m.aviso = telaFormulario, campoNome, ""
	return m.carregarDados()
}

// teclaNoFormulario recebe a tecla inteira, porque aqui as letras são texto.
func (m modelo) teclaNoFormulario(msg tea.KeyMsg) modelo {
	m.aviso = ""
	switch msg.String() {
	case "esc":
		m.atual = telaRequisicoes
		return m
	case "ctrl+t":
		return m.abrirTags()
	case "ctrl+o":
		return m.abrirAnexar()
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
	case campoArquivos:
		m = m.teclaNosArquivos(msg)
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
		Dados:  m.comDados,
	}
	var err error
	if r.Cabecalhos, err = requisicao.LerCabecalhos(m.campos[campoCabecalhos].texto); err == nil {
		r.Arquivos, err = requisicao.LerArquivos(m.campos[campoArquivos].texto)
	}
	if err == nil {
		err = r.Validar()
	}
	if err == nil && len(r.Arquivos) > 0 {
		_, err = m.lerAnexos(r.Arquivos)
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
		r = r.Completar(m.dados)
		return m.guardar(append(nova, r), len(nova)).comemorar()
	}
	nova[m.escolhida] = r
	return m.guardar(nova, m.escolhida).comemorar()
}

// comemorar vale só se deu para salvar.
func (m modelo) comemorar() modelo {
	if m.atual != telaRequisicoes {
		return m
	}
	return m.comentar(personagem.Feliz, "Prontinho, salvei!")
}

// guardar salva a lista e volta para ela. Se não der, fica na mesma tela, para o
// usuário não perder o que escreveu.
func (m modelo) guardar(lista []requisicao.Requisicao, escolhida int) modelo {
	if err := m.salvarLista(lista); err != nil {
		m.aviso = "Não consegui salvar isso..."
		return m
	}
	m.lista, m.escolhida = lista, escolhida
	// Quem foi apagada ou mudou de nome perde a marca.
	m.marcadas = slices.DeleteFunc(slices.Clone(m.marcadas), func(nome string) bool {
		return !slices.ContainsFunc(lista, func(r requisicao.Requisicao) bool { return r.Nome == nome })
	})
	return m.abrirRequisicoes()
}

// verLista mostra as já criadas lado a lado e, embaixo, criar, importar e sair.
func (m modelo) verLista(t tema) string {
	opcao := func(linha int, titulo string) string {
		if m.linha == linha {
			return t.destacar("> " + titulo)
		}
		return "  " + titulo
	}
	return m.verCartoes(t) + "\n" + opcao(linhaCriar, "Criar nova") + "\n" +
		opcao(linhaImportar, "Importar") + "\n" + opcao(linhaSair, "Sair")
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
	if m.marcada(r) {
		metodo, cor = t.destacar(cortar(r.Metodo+" ✓", dentro)), t.destaque
	}
	if i == m.escolhida && m.linha == linhaCartoes {
		contorno, cor = lipgloss.ThickBorder(), t.destaque
		nome = t.destacar(nome)
		if !m.marcada(r) {
			metodo = t.destacar(metodo)
		}
	}
	return lipgloss.NewStyle().
		Border(contorno).
		BorderForeground(cor).
		Padding(0, 1).
		Width(largura - borda).
		Render(metodo + "\n" + nome)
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
	if m.foco == campoNome {
		return m.escreverNome(nome, cortarInicio) // quem digita olha para o fim
	}
	return m.escreverNome(nome, cortar)
}

// escreverNome é como escrever, mas volta para a fonte normal quando o nome é
// comprido demais ou tem letras sem desenho.
func (m modelo) escreverNome(nome string, cortar func(string, int) string) string {
	largura := m.larguraDoTexto()
	if !m.fonteGrande() {
		return cortar(nome, largura)
	}
	if letreiro.Conhece(nome) {
		if grande := m.escrever(nome); lipgloss.Width(grande) <= largura {
			return grande
		}
	}
	return "\n" + cortar(nome, largura) // ocupa as mesmas duas linhas, para nada pular
}

func (m modelo) verFormulario(t tema) string {
	rotulos := [totalCampos]struct{ nome, exemplo string }{
		campoNome:       {"Nome", "Criar usuário"},
		campoMetodo:     {"Método", ""},
		campoURL:        {"URL", "http://localhost:8080/usuarios"},
		campoCabecalhos: {"Cabeçalhos", "Accept: text/html | X-Id: 1"},
		campoCorpo:      {"Corpo", `{"email": "@aleatorio@outlook.com"}`},
		campoArquivos:   {"Arquivo", "ctrl+o escolhe um PDF, foto..."},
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
			if i == campoArquivos && !ativo && m.campos[i].texto != "" {
				valor = cortarInicio(m.campos[i].texto, largura) // o fim tem o nome do arquivo
			}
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
	case m.confirmando:
		return personagem.Assustada, "Não é local! Tem permissão?"
	case m.atual == telaImportar && m.anexando:
		return personagem.Neutra, "Qual arquivo vai junto?"
	case m.atual == telaImportar:
		return personagem.Neutra, "Qual .json ou .csv?"
	case m.atual == telaRequisicoes && m.importou:
		return personagem.Feliz, "Pronto, importei!"
	case m.atual == telaTags && m.importou:
		return personagem.Feliz, "Pronto, importei!"
	case m.atual == telaTags && m.escreveTag():
		return personagem.Focada, "Enter escreve no campo."
	case m.atual == telaTags:
		return personagem.Focada, "Cada envio usa um valor novo."
	case m.atual == telaFormulario && m.foco == campoArquivos && m.campos[campoArquivos].texto == "":
		return personagem.Focada, "ctrl+o escolhe um arquivo."
	case m.atual == telaFormulario && m.foco == campoArquivos:
		return personagem.Focada, "O nome antes do : é o campo."
	case m.atual == telaFormulario && (m.foco == campoURL || m.foco == campoCabecalhos || m.foco == campoCorpo):
		return personagem.Focada, "ctrl+t mostra as tags."
	case m.atual == telaFormulario:
		return personagem.Focada, "Como é essa chamada?"
	case m.atual == telaDetalhes && m.erroAnexos != nil:
		return personagem.Preocupada, m.erroAnexos.Error()
	case m.atual == telaDetalhes && m.dados != nil && !m.lista[m.escolhida].UsaDados(m.dados):
		return personagem.Preocupada, "Falta usar as tags: tecle e."
	case m.atual == telaDetalhes && m.importou:
		return personagem.Feliz, "Pronto, já pus os campos!"
	case m.atual == telaDetalhes && m.plano().Pesado():
		return personagem.Preocupada, fmt.Sprintf("São %s por segundo!", emBytes(m.plano().Peso()))
	case m.atual == telaDetalhes && m.plano().Exagerado() && m.plano().Local():
		return personagem.Preocupada, fmt.Sprintf("Mais de %d não é recomendado!", carga.Recomendado)
	case m.atual == telaDetalhes && m.emGrupo():
		return personagem.Focada, "Juntas! Quantas por segundo?"
	case m.atual == telaDetalhes:
		return personagem.Focada, "Quantas por segundo?"
	case m.linha == linhaImportar:
		return personagem.Neutra, "Trago tudo de um .json!"
	case m.linha == linhaSair:
		return personagem.Neutra, "Voltar para o menu?"
	case len(m.lista) == 0:
		return personagem.Neutra, "Crie a primeira!"
	case m.linha == linhaCartoes && m.emGrupo():
		return personagem.Feliz, fmt.Sprintf("%d juntas! Aperte enter.", len(m.alvos()))
	case m.linha == linhaCartoes && len(m.marcadas) == 1:
		return personagem.Focada, "Marque mais uma com espaço."
	case m.linha == linhaCriar:
		return personagem.Neutra, "Uma nova? Boa!"
	default:
		return personagem.Focada, "Qual vamos testar?"
	}
}
