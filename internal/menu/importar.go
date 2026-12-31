package menu

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/requisicao"
)

const linhasDaPasta = 5 // itens da pasta visíveis de cada vez

// importacao é o estado da tela de importar e do arquivo ligado à requisição.
type importacao struct {
	lerDados  func(arquivo string) (requisicao.Dados, error)
	lerLista  func(arquivo string) ([]requisicao.Requisicao, error) // nil se for de dados
	ehExemplo func(requisicao.Requisicao) bool

	dados     requisicao.Dados // do arquivo da requisição escolhida
	erroDados error

	listarPasta  func(pasta string) ([]requisicao.Item, error)
	pastaInicial string
	pasta        string // a que está aberta em telaImportar
	itens        []requisicao.Item
	busca        campo // filtra a pasta ou, com uma barra, é o caminho inteiro
	itemNaPasta  int   // índice em opcoesDaPasta

	importou bool // acabou de importar, então ela comemora
}

// carregarDados lê o arquivo ligado à requisição escolhida, se houver um.
func (m modelo) carregarDados() modelo {
	m.dados, m.erroDados = nil, nil
	if m.linha == linhaCartoes && len(m.lista) > 0 && m.lista[m.escolhida].Dados != "" {
		m.dados, m.erroDados = m.lerDados(m.lista[m.escolhida].Dados)
	}
	return m
}

// abrirImportar começa na pasta do arquivo atual ou na última que foi aberta. Fora
// dos cartões, importa para uma requisição nova. No exemplo também, para ele continuar
// igual.
func (m modelo) abrirImportar() modelo {
	if m.linha != linhaCartoes || m.ehExemplo(m.lista[m.escolhida]) {
		m.linha = linhaCriar
	}
	m.atual, m.aviso, m.anexando = telaImportar, "", false
	m.marcadas = nil // o arquivo é para uma requisição só
	return m.abrirPrimeiraPasta()
}

func (m modelo) abrirPrimeiraPasta() modelo {
	pastas := []string{m.pasta, m.pastaInicial}
	if atual := m.arquivoAtual(); atual != "" {
		pastas = append([]string{filepath.Dir(atual)}, pastas...)
	}
	for _, pasta := range pastas {
		if pasta == "" {
			continue
		}
		if m = m.abrirPasta(pasta, ""); m.aviso == "" {
			break
		}
	}
	return m
}

// arquivoAtual é o que já está ligado à requisição, ou "".
func (m modelo) arquivoAtual() string {
	if m.criando() || m.anexando {
		return ""
	}
	return m.lista[m.escolhida].Dados
}

// abrirPasta lista a pasta e deixa o cursor no item com esse nome ou, sem ele, no
// primeiro que não seja voltar.
func (m modelo) abrirPasta(pasta, nome string) modelo {
	listar := m.listarPasta
	if m.anexando {
		listar = m.listarArquivos
	}
	itens, err := listar(pasta)
	if err != nil {
		m.aviso = "Não consigo abrir a pasta."
		return m
	}
	m.pasta, m.itens, m.busca, m.aviso = pasta, itens, novoCampo(""), ""
	opcoes := m.opcoesDaPasta()
	m.itemNaPasta = slices.IndexFunc(opcoes, func(o opcaoDaPasta) bool { return o.nome == nome && nome != "" })
	if m.itemNaPasta < 0 {
		m.itemNaPasta = max(0, slices.IndexFunc(opcoes, func(o opcaoDaPasta) bool { return o.acao == abrirItem || o.acao == importarItem }))
	}
	return m
}

type acaoNaPasta int

const (
	subirPasta acaoNaPasta = iota
	soltarArquivo
	abrirItem
	importarItem
)

type opcaoDaPasta struct {
	acao acaoNaPasta
	nome string // do item na pasta
}

// opcoesDaPasta são as linhas da tela. A busca esconde o que não é da pasta.
func (m modelo) opcoesDaPasta() []opcaoDaPasta {
	var opcoes []opcaoDaPasta
	busca := strings.ToLower(strings.TrimSpace(m.busca.texto))
	if busca == "" {
		if filepath.Dir(m.pasta) != m.pasta {
			opcoes = append(opcoes, opcaoDaPasta{acao: subirPasta})
		}
		if m.arquivoAtual() != "" {
			opcoes = append(opcoes, opcaoDaPasta{acao: soltarArquivo})
		}
	}
	for _, item := range m.itens {
		if !strings.Contains(strings.ToLower(item.Nome), busca) {
			continue
		}
		acao := importarItem
		if item.Pasta {
			acao = abrirItem
		}
		opcoes = append(opcoes, opcaoDaPasta{acao, item.Nome})
	}
	return opcoes
}

// ehCaminho diz se o texto foi colado ou arrastado, em vez de ser uma busca.
func (m modelo) ehCaminho() bool {
	texto := strings.TrimSpace(m.busca.texto)
	return strings.ContainsAny(texto, `/\`) || strings.HasPrefix(texto, "~")
}

// chegouOutroCaminho diz se um arquivo foi arrastado ou colado. Ele substitui o que
// estava escrito, porque dois caminhos juntos não servem para nada.
func (m modelo) chegouOutroCaminho(msg tea.KeyMsg) bool {
	novo := strings.TrimLeft(string(msg.Runes), ` '"`)
	if len(msg.Runes) < 2 || !strings.HasPrefix(novo, "/") && !strings.HasPrefix(novo, "~/") && !strings.HasPrefix(novo, "file://") {
		return false
	}
	// Alguns terminais não avisam que o texto foi colado e o entregam em pedaços. Aí só
	// é outro caminho se o anterior já estiver completo.
	anterior := strings.ToLower(strings.TrimRight(m.busca.texto, ` '"`))
	return msg.Paste || strings.HasSuffix(anterior, ".json") || strings.HasSuffix(anterior, ".csv")
}

func (m modelo) teclaNoImportar(msg tea.KeyMsg) modelo {
	m.aviso = ""
	opcoes := m.opcoesDaPasta()
	switch msg.String() {
	case "esc":
		if m.anexando {
			m.atual = telaFormulario
			return m
		}
		if m.criando() {
			m.atual, m.linha = telaRequisicoes, linhaImportar
			return m
		}
		return m.abrirDetalhes()
	case "up":
		if len(opcoes) > 0 {
			m.itemNaPasta = (m.itemNaPasta - 1 + len(opcoes)) % len(opcoes)
		}
	case "down":
		if len(opcoes) > 0 {
			m.itemNaPasta = (m.itemNaPasta + 1) % len(opcoes)
		}
	case "left":
		return m.subir()
	case "right":
		if len(opcoes) > 0 && opcoes[m.itemNaPasta].acao == abrirItem {
			return m.escolherNaPasta(opcoes[m.itemNaPasta])
		}
	case "enter":
		if m.ehCaminho() {
			return m.importar(m.busca.texto)
		}
		if len(opcoes) > 0 {
			return m.escolherNaPasta(opcoes[m.itemNaPasta])
		}
	default:
		antes := m.busca.texto
		if m.chegouOutroCaminho(msg) {
			m.busca = novoCampo("")
		}
		if m.busca = m.busca.tecla(msg); m.busca.texto != antes {
			m.itemNaPasta = 0
		}
	}
	return m
}

func (m modelo) escolherNaPasta(o opcaoDaPasta) modelo {
	switch o.acao {
	case subirPasta:
		return m.subir()
	case soltarArquivo:
		return m.importar("")
	case abrirItem:
		return m.abrirPasta(filepath.Join(m.pasta, o.nome), "")
	default:
		return m.importar(filepath.Join(m.pasta, o.nome))
	}
}

// subir deixa o cursor na pasta de onde saiu.
func (m modelo) subir() modelo {
	return m.abrirPasta(filepath.Dir(m.pasta), filepath.Base(m.pasta))
}

// importar traz as requisições do arquivo. Se ele for de dados, liga à requisição; um
// texto vazio solta o atual. Dos dados só o caminho é salvo: eles continuam no arquivo
// do usuário e são lidos de novo a cada teste.
func (m modelo) importar(texto string) modelo {
	if m.anexando || ehAnexo(texto) {
		return m.anexar(texto)
	}
	var caminho string
	var dados requisicao.Dados
	var novas []requisicao.Requisicao
	if texto != "" {
		var err error
		if caminho, err = requisicao.CaminhoCompleto(texto); err == nil {
			novas, err = m.lerLista(caminho)
		}
		if err == nil && novas != nil {
			return m.importarRequisicoes(novas)
		}
		if err == nil {
			dados, err = m.lerDados(caminho)
		}
		if err != nil {
			m.aviso = err.Error()
			return m
		}
	}
	if m.criando() { // a requisição ainda não existe: o formulário leva o arquivo
		m = m.abrirFormulario(requisicao.Requisicao{Metodo: requisicao.Metodos[0], Dados: caminho})
		m.dados = dados
		m = m.abrirTags()
		m.importou = true
		return m
	}
	nova := slices.Clone(m.lista)
	nova[m.escolhida].Dados = caminho
	nova[m.escolhida] = nova[m.escolhida].Completar(dados)
	if err := m.salvarLista(nova); err != nil {
		m.aviso = "Não consegui salvar isso..."
		return m
	}
	m.lista = nova
	m = m.abrirDetalhes()
	m.importou = caminho != ""
	return m
}

// importarRequisicoes volta para a lista com o cursor na primeira que chegou.
func (m modelo) importarRequisicoes(novas []requisicao.Requisicao) modelo {
	lista, quantas := requisicao.Juntar(m.lista, novas)
	if quantas == 0 {
		m.aviso = "Você já tem todas essas."
		return m
	}
	if m = m.guardar(lista, len(m.lista)); m.atual == telaRequisicoes {
		m.importou = true
	}
	return m
}

func (m modelo) verImportar(t tema) string {
	largura := m.larguraDoTexto()
	const rotulo = "Buscar: "
	linhas := []string{
		t.apagar(cortarInicio(m.pasta, largura)),
		rotulo + m.busca.ver(t, largura-len(rotulo), true, "nome do arquivo"),
	}
	if m.ehCaminho() {
		return strings.Join(append(linhas, "", t.apagar("Enter importa esse caminho.")), "\n")
	}
	vazia := "  Nenhum .json ou .csv aqui."
	if m.anexando {
		vazia = "  Nenhum arquivo aqui."
	}
	opcoes := m.opcoesDaPasta()
	if !slices.ContainsFunc(opcoes, func(o opcaoDaPasta) bool { return o.acao == abrirItem || o.acao == importarItem }) {
		linhas = append(linhas, t.apagar(vazia))
	}
	visiveis := linhasDaPasta + 2 - len(linhas) // o aviso ocupa o lugar de um item
	inicio := max(0, min(m.itemNaPasta-visiveis/2, len(opcoes)-visiveis))
	for i := inicio; i < min(len(opcoes), inicio+visiveis); i++ {
		texto := cortar(m.nomeDaOpcao(opcoes[i]), largura-2)
		if i == m.itemNaPasta {
			linhas = append(linhas, t.destacar("> "+texto))
		} else {
			linhas = append(linhas, "  "+texto)
		}
	}
	return strings.Join(linhas, "\n")
}

func (m modelo) nomeDaOpcao(o opcaoDaPasta) string {
	switch o.acao {
	case subirPasta:
		return "../"
	case soltarArquivo:
		return "Tirar " + filepath.Base(m.arquivoAtual())
	case abrirItem:
		return o.nome + "/"
	default:
		return o.nome
	}
}

// resumoDosDados aparece nos detalhes: "emails.csv · 30 linhas".
func (m modelo) resumoDosDados() string {
	r := m.lista[m.escolhida]
	if r.Dados == "" {
		return m.resumoDosAnexos()
	}
	nome := filepath.Base(r.Dados)
	switch {
	case m.erroDados != nil:
		return nome + " · com problema"
	case !r.UsaDados(m.dados):
		return nome + " · sem uso"
	case len(m.dados) == 1:
		return nome + " · 1 linha"
	}
	return fmt.Sprintf("%s · %d linhas", nome, len(m.dados))
}
