package menu

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/carga"
	"herbus/internal/personagem"
)

const linhasDoHistorico = 6 // testes visíveis na lista

// Os gráficos de um teste, na ordem em que ←/→ passam por eles.
const (
	graficoTempo = iota
	graficoFaixas
	graficoVazao
	totalDeGraficos
)

// historico é a lista dos testes salvos e o que está aberto.
type historico struct {
	listarTestes func() ([]carga.Registro, error)
	lerTeste     func(arquivo string) (carga.Analise, error)

	registros     []carga.Registro
	erroNaLista   error
	registro      int            // selecionado na lista
	analise       *carga.Analise // nil enquanto o arquivo é lido
	erroNaAnalise error
	qualGrafico   int
	voltarDaqui   tela // de onde os gráficos foram abertos
}

// analiseMsg chega quando a leitura de um CSV termina.
type analiseMsg struct {
	arquivo string
	analise carga.Analise
	err     error
}

func (m modelo) abrirHistorico() modelo {
	m.atual, m.registro = telaHistorico, 0
	m.registros, m.erroNaLista = m.listarTestes()
	return m
}

// abrirAnalise lê o CSV em segundo plano: um teste grande leva um tempo, e a tela não
// pode travar.
func (m modelo) abrirAnalise() (modelo, tea.Cmd) {
	if m.atual != telaAnalise {
		m.voltarDaqui, m.qualGrafico = m.atual, graficoTempo
	}
	m.atual, m.analise, m.erroNaAnalise = telaAnalise, nil, nil
	arquivo, ler := m.registros[m.registro].Arquivo, m.lerTeste
	return m, func() tea.Msg {
		a, err := ler(arquivo)
		return analiseMsg{arquivo, a, err}
	}
}

// abrirUltimoTeste mostra os gráficos do que acabou de terminar.
func (m modelo) abrirUltimoTeste() (modelo, tea.Cmd) {
	registros, _ := m.listarTestes()
	for i, r := range registros {
		if r.Arquivo == m.resumo.Arquivo {
			m.registros, m.registro = registros, i
			return m.abrirAnalise()
		}
	}
	return m, nil
}

func (m modelo) receberAnalise(msg analiseMsg) modelo {
	if m.atual != telaAnalise || m.registros[m.registro].Arquivo != msg.arquivo {
		return m // o usuário já foi para outro
	}
	m.analise, m.erroNaAnalise = &msg.analise, msg.err
	return m
}

func (m modelo) teclaNoHistorico(tecla string) (modelo, tea.Cmd) {
	total := len(m.registros)
	if total == 0 {
		return m, nil
	}
	switch tecla {
	case "up", "k":
		m.registro = (m.registro - 1 + total) % total
	case "down", "j":
		m.registro = (m.registro + 1) % total
	case "enter":
		return m.abrirAnalise()
	}
	return m, nil
}

func (m modelo) teclaNaAnalise(tecla string) (modelo, tea.Cmd) {
	switch tecla {
	case "esc", "q", "backspace", "enter":
		m.atual = m.voltarDaqui
	case "left", "h":
		m.qualGrafico = (m.qualGrafico - 1 + totalDeGraficos) % totalDeGraficos
	case "right", "l":
		m.qualGrafico = (m.qualGrafico + 1) % totalDeGraficos
	case "up", "k", "down", "j":
		if m.voltarDaqui != telaHistorico {
			break
		}
		antes := m.registro
		if m, _ = m.teclaNoHistorico(tecla); m.registro != antes {
			return m.abrirAnalise()
		}
	}
	return m, nil
}

func (m modelo) reacaoNoHistorico() (personagem.Humor, string) {
	if m.atual == telaHistorico {
		switch {
		case m.erroNaLista != nil:
			return personagem.Preocupada, m.erroNaLista.Error()
		case len(m.registros) == 0:
			return personagem.Neutra, "Ainda não tem nada aqui."
		}
		return personagem.Neutra, "Qual você quer rever?"
	}
	a := m.analise
	switch {
	case m.erroNaAnalise != nil:
		return personagem.Preocupada, m.erroNaAnalise.Error()
	case a == nil:
		return personagem.Focada, "Deixa eu ler isso..."
	case a.Erros > 0 && a.PorCodigo[0] == a.Concluidas:
		return personagem.Triste, "Aqui ela não respondeu nada."
	case a.Erros > 1 && 10*a.Erros >= a.Concluidas:
		return personagem.Assustada, "Esse teve muitos erros!"
	case a.P95 >= time.Second:
		return personagem.Preocupada, "Esse foi bem lento."
	case a.P95 >= 20*time.Millisecond && a.P95 >= 3*a.P50:
		return personagem.Preocupada, "Uma parte esperou bem mais."
	}
	return personagem.Feliz, "Quase todas foram rápidas!"
}

func (m modelo) verHistorico(t tema) string {
	if len(m.registros) == 0 {
		return "Os testes que você fizer\naparecem aqui."
	}
	inicio := max(0, min(m.registro-linhasDoHistorico/2, len(m.registros)-linhasDoHistorico))
	var linhas []string
	for i := inicio; i < min(len(m.registros), inicio+linhasDoHistorico); i++ {
		r := m.registros[i]
		quando := r.Quando.Format("02/01 15:04") + "  "
		nome := cortar(r.Nome, m.larguraDoTexto()-len(quando)-2)
		if i == m.registro {
			linhas = append(linhas, t.destacar("> "+quando+nome))
		} else {
			linhas = append(linhas, "  "+t.apagar(quando)+nome)
		}
	}
	return strings.Join(linhas, "\n")
}

// verAnalise mostra os números e, no espaço que sobrar, o gráfico escolhido.
func (m modelo) verAnalise(t tema, altura int) string {
	largura, a := m.larguraDoTexto(), m.analise
	if a == nil {
		return "Lendo o teste..."
	}
	if m.erroNaAnalise != nil {
		return "Não dá para mostrar esse."
	}
	quando := m.registros[m.registro].Quando.Format("02/01 15:04")
	linhas := []string{
		t.apagar(cortar(fmt.Sprintf("%s · %d em %s", quando, a.Concluidas, relogio(a.Duracao)), largura)),
		t.destacar(cortar("p95 "+emTempo(a.P95)+" · p99 "+emTempo(a.P99), largura)),
		m.ajuda("média "+emTempo(a.Media)+" · metade até "+emTempo(a.P50)+" · máx. "+emTempo(a.Maxima),
			cortar("média "+emTempo(a.Media)+" · máx. "+emTempo(a.Maxima), largura)),
		cortar(codigos(carga.Resumo{PorCodigo: a.PorCodigo}), largura),
	}
	titulo, g := m.montarGrafico(*a)
	linhas = append(linhas, cortar(fmt.Sprintf("‹ %s ›", titulo), largura))
	const eixo = 1
	return strings.Join(append(linhas, g.desenhar(t, largura, max(2, altura-len(linhas)-eixo))), "\n")
}

func (m modelo) montarGrafico(a carga.Analise) (string, grafico) {
	var g grafico
	tempo := func(v float64) string { return emTempo(time.Duration(v)) }
	g.eixo = func(largura int) string { return entrePontas("0s", relogio(a.Duracao), largura) }
	switch m.qualGrafico {
	case graficoFaixas:
		for _, f := range a.Faixas {
			g.cheia = append(g.cheia, float64(f))
		}
		g.degraus, g.escrever = true, inteiro
		g.eixo = func(largura int) string { return entrePontas("0 ms", "p99: "+emTempo(a.P99), largura) }
		return m.ajuda("Quantas respostas em cada tempo", "Respostas em cada tempo"), g
	case graficoVazao:
		var respostas, erros []float64
		for _, s := range a.Segundos {
			respostas = append(respostas, float64(s.Respostas))
			erros = append(erros, float64(s.Falhas))
		}
		g.escrever = inteiro
		if a.Erros == 0 {
			g.cheia = respostas
			return "Respostas por segundo", g
		}
		// Os erros são a parte cheia: uma linha sumiria dentro das respostas.
		g.cheia, g.linha = erros, respostas
		return m.ajuda("Por segundo · cheio: erros · linha: respostas", "Erros (cheio) e respostas"), g
	}
	for _, s := range a.Segundos {
		if s.P95 == 0 { // nenhuma começou nele, como depois da última rodada
			continue
		}
		g.cheia = append(g.cheia, float64(s.P50))
		g.linha = append(g.linha, float64(s.P95))
	}
	g.escrever = tempo
	return m.ajuda("Tempo · cheio: metade das respostas · linha: p95", "Tempo: metade e p95"), g
}

func inteiro(v float64) string { return strconv.Itoa(int(v)) }

// alturaDaAnalise é o que sobra no painel depois do título, da ajuda, da fala e dos
// espaços entre eles.
func alturaDaAnalise(painel int, titulo, ajuda string) int {
	const fala, espacos = 1, 3
	return painel - lipgloss.Height(titulo) - lipgloss.Height(ajuda) - fala - espacos
}
