package menu

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/carga"
	"herbus/internal/personagem"
)

// Os campos da tela de detalhes, na ordem em que ↑/↓ passam por eles. O último é o
// botão.
const (
	linhaTamanho = iota
	linhaHoras
	linhaMinutos
	linhaSegundos
	botaoIniciar
	totalNoTeste
)

// numeros descreve os campos que são números.
var numeros = [botaoIniciar]struct {
	nome   string
	maximo int
}{
	linhaTamanho:  {"Tamanho", carga.MaximoDeRequisicoes},
	linhaHoras:    {"Horas", 23},
	linhaMinutos:  {"Minutos", 59},
	linhaSegundos: {"Segundos", 59},
}

const larguraDaColuna = 8 // "Segundos", o nome mais comprido

// valoresIniciais pedem 100 requisições por segundo, durante 10 segundos.
var valoresIniciais = [botaoIniciar]int{linhaTamanho: 100, linhaSegundos: 10}

// Teste é um teste de carga em andamento.
type Teste interface {
	Resumo() carga.Resumo
	Parar()
	Esperar()
}

// ensaio é o que a tela de detalhes pede e o que a de andamento mostra.
type ensaio struct {
	iniciar func(carga.Plano) (Teste, error)

	valores     [botaoIniciar]int
	noTeste     int // campo selecionado
	seta        seta
	digitando   bool // o próximo número continua o valor, em vez de começar outro
	confirmando bool // a API é de fora, e falta o segundo enter

	teste  Teste // nil antes do primeiro
	resumo carga.Resumo
	visto  carga.Resumo // o que a personagem já percebeu
}

func (m modelo) plano() carga.Plano {
	v := m.valores
	var chamadas []carga.Chamada
	for i, r := range m.alvos() {
		c := carga.Chamada{Requisicao: r}
		if i < len(m.anexos) {
			c.Anexos = m.anexos[i]
		}
		chamadas = append(chamadas, c)
	}
	return carga.Plano{
		Chamadas:   chamadas,
		PorSegundo: v[linhaTamanho],
		Duracao: time.Duration(v[linhaHoras])*time.Hour + time.Duration(v[linhaMinutos])*time.Minute +
			time.Duration(v[linhaSegundos])*time.Second,
	}
}

func (m modelo) abrirDetalhes() modelo {
	m.atual, m.noTeste, m.digitando = telaDetalhes, linhaTamanho, false
	m.importou = false
	m = m.carregarAnexos()
	if m.emGrupo() { // cada uma tem os seus dados, que só são lidos ao iniciar
		m.dados, m.erroDados = nil, nil
		return m
	}
	return m.carregarDados()
}

func (m modelo) teclaNosDetalhes(tecla string) modelo {
	apagar, iniciar := m.apagando, m.confirmando
	m.apagando, m.confirmando, m.aviso = false, false, ""
	m.importou = false
	digitando := m.digitando
	m.digitando = false

	if m.emGrupo() && (tecla == "e" || tecla == "i" || tecla == "x") {
		m.aviso = "Isso é só com uma por vez."
		return m
	}
	switch tecla {
	case "esc", "q":
		m.atual = telaRequisicoes
	case "up", "k", "shift+tab":
		m.seta = seta{}
		m.noTeste = (m.noTeste - 1 + totalNoTeste) % totalNoTeste
	case "down", "j", "tab":
		m.seta = seta{}
		m.noTeste = (m.noTeste + 1) % totalNoTeste
	case "left", "h":
		m = m.mudarValor(-1)
	case "right", "l":
		m = m.mudarValor(1)
	case "enter":
		if m.noTeste != botaoIniciar {
			m.noTeste++
			break
		}
		return m.iniciarTeste(iniciar)
	case "e":
		return m.abrirFormulario(m.lista[m.escolhida])
	case "i":
		return m.abrirImportar()
	case "t":
		return m.abrirTags()
	case "x":
		if !apagar {
			m.apagando = true
			break
		}
		i := m.escolhida
		if m = m.guardar(slices.Delete(slices.Clone(m.lista), i, i+1), max(0, i-1)); m.atual == telaRequisicoes {
			m = m.comentar(personagem.Triste, "Lá se foi ela...")
		}
		return m
	case "backspace":
		if m.noTeste != botaoIniciar {
			m.valores[m.noTeste] /= 10
			m.digitando = true
		}
	default:
		if algarismo, err := strconv.Atoi(tecla); err == nil && len(tecla) == 1 && m.noTeste != botaoIniciar {
			m = m.digitar(algarismo, digitando)
		}
	}
	return m
}

func (m modelo) digitar(algarismo int, continua bool) modelo {
	novo := algarismo
	if continua {
		novo += 10 * m.valores[m.noTeste]
	}
	if novo > numeros[m.noTeste].maximo {
		novo = algarismo // não cabe, então começa outro
	}
	m.valores[m.noTeste], m.digitando = novo, true
	return m
}

// seta lembra há quantos passos ←/→ está apertada.
type seta struct {
	sentido, seguidos int
	quadro            int // do último passo
}

// O terminal não avisa quando a tecla é solta. Uma tecla segurada se repete umas 30
// vezes por segundo, mais rápido do que alguém consegue apertar várias vezes.
const quadrosEntreRepeticoes = int(100 * time.Millisecond / intervalo)

func (s seta) apertar(sentido, quadro int) seta {
	if sentido != s.sentido || quadro-s.quadro > quadrosEntreRepeticoes {
		return seta{sentido: sentido, quadro: quadro}
	}
	return seta{sentido: sentido, seguidos: s.seguidos + 1, quadro: quadro}
}

// passo cresce enquanto a seta fica apertada: 1, 10, 100 e 1000.
func (s seta) passo() int {
	switch {
	case s.seguidos < 12:
		return 1
	case s.seguidos < 36:
		return 10
	case s.seguidos < 72:
		return 100
	}
	return 1000
}

func (m modelo) mudarValor(sentido int) modelo {
	if m.noTeste == botaoIniciar {
		return m
	}
	maximo, valor := numeros[m.noTeste].maximo, m.valores[m.noTeste]
	if m.noTeste != linhaTamanho { // como em um relógio, depois do 59 vem o 0
		m.valores[m.noTeste] = (valor + sentido + maximo + 1) % (maximo + 1)
		return m
	}
	m.seta = m.seta.apertar(sentido, m.quadro)
	passo := m.seta.passo()
	if sentido > 0 {
		m.valores[linhaTamanho] = min((valor/passo+1)*passo, maximo) // de 137, vai para 140
		return m
	}
	for passo > 1 && passo >= valor { // freia perto do fim, em vez de cair direto no 1
		passo /= 10
	}
	m.valores[linhaTamanho] = max((valor-1)/passo*passo, 1)
	return m
}

func (m modelo) iniciarTeste(confirmado bool) modelo {
	if m = m.carregarAnexos(); m.erroAnexos != nil { // podem ter mudado no disco
		m.aviso = m.erroAnexos.Error()
		return m
	}
	p := m.plano()
	if err := p.Validar(); err != nil {
		m.aviso = err.Error()
		return m
	}
	for i := range p.Chamadas {
		c := &p.Chamadas[i]
		if c.Requisicao.Dados == "" {
			continue
		}
		// O arquivo pode ter mudado desde que foi importado.
		var err error
		if c.Dados, err = m.lerDados(c.Requisicao.Dados); err != nil {
			m.aviso = err.Error()
			return m
		}
	}
	if !p.Local() && !confirmado {
		m.confirmando = true
		return m
	}
	teste, err := m.iniciar(p)
	if err != nil {
		m.aviso = "Não consegui criar o CSV..."
		return m
	}
	m.teste, m.resumo, m.atual = teste, teste.Resumo(), telaTeste
	m.visto = m.resumo
	return m
}

// acompanharTeste atualiza os números a cada quadro. A expressão muda no máximo uma vez
// por segundo, para o rosto não tremer quando a API falha de vez em quando.
func (m modelo) acompanharTeste() modelo {
	m.resumo = m.teste.Resumo()
	if m.resumo.Acabou || m.quadro%int(time.Second/intervalo) == 0 {
		m.visto = m.resumo
	}
	return m
}

// teclaNoTeste para o teste e, depois que ele acaba, volta para os detalhes.
func (m modelo) teclaNoTeste(tecla string) (modelo, tea.Cmd) {
	acabou := m.resumo.Acabou
	switch tecla {
	case "esc", "q":
		if !acabou {
			m.teste.Parar()
			return m, nil
		}
		m.atual = telaDetalhes
	case "g":
		if acabou {
			return m.abrirUltimoTeste()
		}
	case "enter":
		if acabou {
			m.atual = telaDetalhes
		}
	}
	return m, nil
}

func (m modelo) verDetalhes(t tema) string {
	p := m.plano()
	endereco := t.apagar(cortar(m.enderecos(), m.larguraDoTexto()))
	tamanho := m.rotulo(t, linhaTamanho) + m.verNumero(t, linhaTamanho, strconv.Itoa(m.valores[linhaTamanho]))

	// O tempo é um relógio: os nomes em cima e os números embaixo.
	var nomes, tempos []string
	for i := linhaHoras; i <= linhaSegundos; i++ {
		coluna := lipgloss.NewStyle().Width(larguraDaColuna).Align(lipgloss.Center)
		nome := t.apagar(numeros[i].nome)
		if i == m.noTeste {
			nome = t.destacar(numeros[i].nome)
		}
		nomes = append(nomes, coluna.Render(nome))
		tempos = append(tempos, coluna.Render(m.verNumero(t, i, fmt.Sprintf("%02d", m.valores[i]))))
	}
	divisa := t.apagar(" │ ")

	porSegundo, arquivo := " por segundo", ""
	if m.emGrupo() {
		porSegundo = " de cada"
		if m.larguraDoTexto() >= 45 {
			porSegundo = " por segundo, de cada uma"
		}
	} else {
		arquivo = m.resumoDosDados()
	}
	botao := "Iniciar"
	if m.confirmando {
		botao = "Iniciar mesmo assim"
	}
	if m.noTeste == botaoIniciar {
		botao = t.destacar("> " + botao)
	} else {
		botao = "  " + botao
	}
	if !m.confirmando {
		total := fmt.Sprintf(" · %d no total", p.Total())
		botao += t.apagar(cortar(total, m.larguraDoTexto()-lipgloss.Width(botao)))
	}
	return strings.Join([]string{
		endereco,
		tamanho + t.apagar(cortar(porSegundo, m.larguraDoTexto()-lipgloss.Width(tamanho))),
		t.apagar(cortar(arquivo, m.larguraDoTexto())),
		strings.Join(nomes, divisa),
		strings.Join(tempos, divisa),
		botao,
	}, "\n")
}

func (m modelo) rotulo(t tema, campo int) string {
	nome := fmt.Sprintf("%-*s", larguraDoRotulo, numeros[campo].nome)
	if campo == m.noTeste {
		return t.destacar(nome)
	}
	return t.apagar(nome)
}

// verNumero põe o número entre colchetes quando é ele que ←/→ mudam.
func (m modelo) verNumero(t tema, campo int, numero string) string {
	if campo == m.noTeste {
		return t.destacar("[" + numero + "]")
	}
	return " " + numero + " "
}

func (m modelo) tituloDoTeste() string {
	switch {
	case !m.resumo.Acabou:
		return "Testando"
	case m.resumo.Parado:
		return "Parado"
	default:
		return "Resultado"
	}
}

func (m modelo) verTeste(t tema) string {
	r, largura := m.resumo, m.larguraDoTexto()
	progresso := fmt.Sprintf("%d de %d em %s", r.Concluidas, r.Total, relogio(r.Decorrido))
	tempos := "Esperando a primeira resposta."
	if r.Respondidas() > 0 {
		tempos = "média " + emTempo(r.Media) + " · máx. " + emTempo(r.Maxima)
		if r.Acabou {
			p := "p95 " + emTempo(r.P95) + " · p99 " + emTempo(r.P99)
			tempos = m.ajuda("média "+emTempo(r.Media)+" · "+p, p)
		}
	} else if r.Acabou {
		tempos = "Nenhuma resposta."
	}
	linhas := []string{barra(t, r.Concluidas, r.Total, largura), progresso, t.destacar(cortar(codigos(r), largura)), tempos}
	if len(r.Partes) > 1 {
		linhas = append(linhas[:3], verPartes(r.Partes, largura)...)
	}
	for i := range linhas {
		linhas[i] = cortar(linhas[i], largura)
	}
	if r.Acabou && len(r.Partes) > 1 { // as partes ocuparam o lugar da pasta
		linhas = append(linhas, t.apagar(cortarInicio(r.Arquivo, largura)))
	} else if r.Acabou {
		pasta, nome := filepath.Split(r.Arquivo)
		linhas = append(linhas, t.apagar(cortar("Salvo em "+pasta, largura)), t.apagar(cortarInicio(nome, largura)))
	} else {
		linhas = append(linhas, t.apagar(cortar(agora(r), largura)))
	}
	return strings.Join(linhas, "\n")
}

// agora mostra os números por trás da expressão da personagem.
func agora(r carga.Resumo) string {
	erros := 0
	if r.Recente.Concluidas > 0 {
		erros = 100 * r.Recente.Erros / r.Recente.Concluidas
	}
	return fmt.Sprintf("fila %d · erros %d%% · %s", r.Atrasadas, erros, emTempo(r.Recente.Media))
}

func barra(t tema, feitas, total, largura int) string {
	const espacoDoNumero = 5 // " 100%"
	cheias, porcento := 0, 0
	if total > 0 {
		cheias, porcento = (largura-espacoDoNumero)*feitas/total, 100*feitas/total
	}
	return t.destacar(strings.Repeat("█", cheias)) + t.apagar(strings.Repeat("░", largura-espacoDoNumero-cheias)) +
		fmt.Sprintf(" %3d%%", porcento)
}

// codigos lista as respostas, da mais comum para a mais rara: "200: 90 · 404: 10".
func codigos(r carga.Resumo) string {
	var todos []int
	for codigo := range r.PorCodigo {
		todos = append(todos, codigo)
	}
	slices.SortFunc(todos, func(a, b int) int {
		return cmp.Or(cmp.Compare(r.PorCodigo[b], r.PorCodigo[a]), cmp.Compare(a, b))
	})
	var partes []string
	for _, codigo := range todos {
		nome := strconv.Itoa(codigo)
		if codigo == 0 {
			nome = "sem resposta"
		}
		partes = append(partes, fmt.Sprintf("%s: %d", nome, r.PorCodigo[codigo]))
	}
	return strings.Join(partes, " · ")
}

// relogio mostra 1h02m03s, sem as partes que são zero à esquerda.
func relogio(d time.Duration) string {
	d = d.Round(time.Second)
	h, m, s := int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60
	switch {
	case h > 0:
		return fmt.Sprintf("%dh%02dm%02ds", h, m, s)
	case m > 0:
		return fmt.Sprintf("%dm%02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// emTempo usa milissegundos e passa para segundos a partir de um, para caber em janelas estreitas.
func emTempo(d time.Duration) string {
	if d >= time.Second {
		return comVirgula(d.Seconds()) + " s"
	}
	return comVirgula(float64(d.Microseconds())/1000) + " ms"
}

// comVirgula usa uma casa decimal, só quando ela não é zero.
func comVirgula(n float64) string {
	return strings.Replace(strings.TrimSuffix(strconv.FormatFloat(n, 'f', 1, 64), ".0"), ".", ",", 1)
}

// reacaoNoTeste mostra no rosto como a API está agora e, no fim, como ela foi.
func (m modelo) reacaoNoTeste() (personagem.Humor, string) {
	r := m.visto
	if r.Erro != nil {
		return personagem.Assustada, "Não consegui gravar o CSV!"
	}
	switch saude := r.Saude(); saude {
	case carga.Muda:
		return personagem.Triste, personagem.Triste.Fala()
	case carga.Caiu:
		return personagem.Morta, personagem.Morta.Fala()
	case carga.MuitosErros:
		return personagem.Assustada, personagem.Assustada.Fala()
	case carga.Gargalo:
		if r.Faltaram() {
			return personagem.Preocupada, "Nem todas saíram a tempo."
		}
		if r.Acabou {
			return personagem.Preocupada, "Teve gargalo aos " + relogio(r.GargaloEm) + "."
		}
		return personagem.Assustada, "Gargalo! A fila está enorme!"
	case carga.Piorou:
		return personagem.Preocupada, "Ficou mais lenta. É gargalo?"
	case carga.Lenta:
		return personagem.Preocupada, personagem.Preocupada.Fala()
	case carga.ComErros:
		return personagem.Preocupada, "Apareceram uns erros..."
	default:
		switch {
		case r.Parado:
			return personagem.Neutra, "Paramos no meio."
		case r.Acabou:
			return personagem.Feliz, personagem.Feliz.Fala()
		case saude == carga.Bem && r.GargaloEm > 0:
			return personagem.Feliz, "Ufa, ela se recuperou!"
		case saude == carga.Bem:
			return personagem.Feliz, "Ela está aguentando bem!"
		}
		return personagem.Focada, personagem.Focada.Fala()
	}
}

// encerrar garante que o CSV fique completo quando o programa fecha no meio.
func (m modelo) encerrar() {
	if m.teste != nil {
		m.teste.Parar()
		m.teste.Esperar()
	}
}
