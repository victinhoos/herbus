package menu

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"herbus/internal/letreiro"
	"herbus/internal/personagem"
)

// Medidas do painel, sem contar a borda. São fixas para ele não pular entre as telas.
const (
	larguraNormal, alturaNormal = 34, 11
	larguraGrande, alturaGrande = 40, 16

	alturaComGrafico = 20

	alturaMinimaGrande = 13 // o que a lista de itens ocupa com a fonte grande

	larguraRequisicoes = 60 // os cartões e as URLs precisam de espaço

	margem      = 2 // colunas entre a borda e o texto
	borda       = 2 // um caractere de cada lado
	espacoEntre = 3 // colunas entre o painel e a arte
)

// View só desenha: não altera estado nem toma decisões do programa.
func (m modelo) View() string {
	c := m.cenaAtual()
	return m.varrer(m.desenhar(c), c)
}

func (m modelo) desenhar(c cena) string {
	t := temas[indiceDoTema(m.cfg.Tema)]
	saida := m.painel(t, c.fala)

	livre := m.largura - lipgloss.Width(saida) - espacoEntre
	nome := logoAoLado(livre)
	if nome == nil && lipgloss.Height(saida)+len(logoPequeno)+1 <= m.altura {
		// Sem espaço ao lado, o logo vai para cima do painel.
		emCima := strings.Join(t.pintarLogo(logoPequeno), "\n")
		saida = lipgloss.JoinVertical(lipgloss.Center, emCima, "", saida)
	}

	arte := personagem.Desenhar(c.rosto, m.segundos(), livre, m.altura)
	if arte != "" {
		arte = lipgloss.Place(livre, m.altura, lipgloss.Left, lipgloss.Center, arte)
		espaco := strings.Repeat(" ", espacoEntre)
		saida = lipgloss.JoinHorizontal(lipgloss.Center, saida, espaco, t.pintarArte(arte, nome))
	}
	return t.pintar(saida, m.largura, m.altura)
}

func (m modelo) painel(t tema, fala string) string {
	altura := alturaNormal
	if m.fonteGrande() {
		altura = alturaGrande
	}
	if m.atual == telaAnalise {
		altura = alturaComGrafico
	}
	altura = min(altura, m.altura-borda) // encolhe em janelas baixas

	titulo, corpo, ajuda := m.conteudo(t, altura)
	fala = lipgloss.NewStyle().Italic(true).Render("“" + fala + "”")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.destaque).
		Padding(0, margem).
		Width(m.larguraDoPainel()).
		Height(altura).
		Render(empilhar(altura, t.destacar(titulo), corpo, t.apagar(ajuda), fala))
}

func (m modelo) larguraDoPainel() int {
	switch m.atual {
	case telaRequisicoes, telaFormulario, telaDetalhes, telaImportar, telaTags, telaTeste, telaHistorico, telaAnalise:
		// Só alarga se ainda sobrar lugar para a personagem.
		if m.largura >= larguraRequisicoes+borda+espacoEntre+colunasDoRosto {
			return larguraRequisicoes
		}
	}
	if m.fonteGrande() {
		return larguraGrande
	}
	return larguraNormal
}

func (m modelo) larguraDoTexto() int { return m.larguraDoPainel() - 2*margem }

// conteudo devolve o que a tela atual mostra no painel.
func (m modelo) conteudo(t tema, altura int) (titulo, corpo, ajuda string) {
	switch m.atual {
	case telaRequisicoes:
		return m.escrever("Requisições"), m.verLista(t), m.ajuda("setas mover · enter abrir · alt+enter marcar várias\ni importar arquivo · t tags · esc voltar",
			"alt+enter marcar várias\ni importar · t tags · esc")
	case telaFormulario:
		return m.tituloDoFormulario(), m.verFormulario(t), m.ajuda("↑/↓ campo · ←/→ mover · ctrl+o anexar arquivo\nctrl+s salvar · ctrl+t tags · esc cancelar",
			"ctrl+o arquivo · esc cancelar\nctrl+s salvar · ctrl+t tags")
	case telaDetalhes:
		nome := m.tituloDosDetalhes()
		if m.emGrupo() {
			return nome, m.verDetalhes(t), "↑/↓ mover · ←/→ mudar\nesc voltar"
		}
		return nome, m.verDetalhes(t), m.ajuda("↑/↓ mover · ←/→ mudar · e editar · x apagar\ni importar tags · t ver tags · esc voltar",
			"i importar · t tags · esc\ne editar · x apagar")
	case telaImportar:
		titulo = "Importar"
		if m.anexando {
			titulo = "Arquivo"
		}
		return m.escrever(titulo), m.verImportar(t), m.ajuda("↑/↓ escolher · enter abrir · ← pasta de cima\ndigite para buscar · esc cancelar",
			"enter abrir · ← pasta de cima\ndigite para buscar · esc")
	case telaTags:
		return m.escrever("Tags"), m.verTags(t), "↑/↓ ver · enter escolher · esc"
	case telaTeste:
		ajuda = "esc parar"
		if m.resumo.Acabou {
			ajuda = "enter voltar · g gráficos"
		}
		return m.escrever(m.tituloDoTeste()), m.verTeste(t), ajuda
	case telaHistorico:
		if len(m.registros) == 0 {
			return m.escrever("Histórico"), m.verHistorico(t), "esc voltar"
		}
		return m.escrever("Histórico"), m.verHistorico(t), "↑/↓ escolher · enter abrir\nesc voltar"
	case telaAnalise:
		titulo = m.escreverNome(m.registros[m.registro].Nome, cortar)
		ajuda = "←/→ gráfico · esc voltar"
		if m.voltarDaqui == telaHistorico {
			ajuda = m.ajuda("←/→ gráfico · ↑/↓ outro teste · esc voltar", "←/→ gráfico · ↑/↓ teste · esc")
		}
		return titulo, m.verAnalise(t, alturaDaAnalise(altura, titulo, ajuda)), ajuda
	case telaConfig:
		return m.escrever("Config"), m.listaDeOpcoes(t), "↑/↓ opção · ←/→ trocar\nesc voltar"
	case telaExpressoes:
		return m.escrever(m.galeria.String()), "Quando: " + m.galeria.Situacao(), "←/→ trocar · esc voltar"
	default:
		titulo = lipgloss.JoinHorizontal(lipgloss.Bottom, m.escrever("Painel"), " de Controle")
		return titulo, m.listaDeItens(t), "↑/↓ navegar · enter escolher\ne expressões · esc fechar"
	}
}

// ajuda escolhe o texto que cabe no painel, que encolhe em janelas estreitas.
func (m modelo) ajuda(completa, curta string) string {
	if lipgloss.Width(completa) <= m.larguraDoTexto() {
		return completa
	}
	return curta
}

func (m modelo) listaDeItens(t tema) string {
	linhas := make([]string, len(itens))
	for i, it := range itens {
		linhas[i] = m.escrever("  " + it.titulo)
		if i == m.cursor {
			linhas[i] = t.destacar(m.escrever("> " + it.titulo))
		}
	}
	return strings.Join(linhas, "\n")
}

// escrever usa o tamanho de fonte escolhido em Config. Serve para títulos, itens e
// valores: a ajuda e a fala são compridas demais para a fonte grande.
func (m modelo) escrever(texto string) string {
	if m.fonteGrande() {
		return letreiro.Escrever(texto)
	}
	return texto
}

// fonteGrande diz se a fonte grande está em uso. Não basta ela ter sido escolhida:
// a janela precisa ter espaço.
func (m modelo) fonteGrande() bool {
	return m.cfg.FonteGrande && m.largura >= larguraGrande+borda && m.altura >= alturaMinimaGrande+borda
}

// empilhar põe um bloco embaixo do outro. As linhas que sobram na altura viram
// espaço entre eles.
func empilhar(altura int, blocos ...string) string {
	sobra := altura
	for _, b := range blocos {
		sobra -= lipgloss.Height(b)
	}
	var s strings.Builder
	for i, b := range blocos {
		if i > 0 {
			s.WriteString("\n")
			if sobra > 0 {
				s.WriteString("\n") // a segunda quebra deixa uma linha em branco
				sobra--
			}
		}
		s.WriteString(b)
	}
	return s.String()
}
