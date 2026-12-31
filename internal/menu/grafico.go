package menu

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"herbus/internal/braille"
)

// grafico desenha uma série cheia, de baixo para cima, e outra só com o contorno.
type grafico struct {
	cheia, linha []float64
	degraus      bool // cada valor é uma barra, sem ligar um ao outro
	escrever     func(float64) string
	eixo         func(largura int) string // o que vai embaixo
}

func (g grafico) desenhar(t tema, largura, altura int) string {
	topo := 0.0
	for _, v := range slices.Concat(g.cheia, g.linha) {
		topo = max(topo, v)
	}
	maior := g.escrever(topo)
	margemDoEixo := lipgloss.Width(maior)
	colunas := max(1, largura-margemDoEixo-1)

	pontos := make([][]bool, altura*braille.Altura)
	for y := range pontos {
		pontos[y] = make([]bool, colunas*braille.Largura)
	}
	// alturaDe conta os pontos acesos na coluna. O que não é zero aparece sempre.
	alturaDe := func(serie []float64, x int) int {
		v := g.valor(serie, x, len(pontos[0]))
		if v <= 0 {
			return 0
		}
		return max(1, int(v/topo*float64(len(pontos))+0.5))
	}
	for x := range pontos[0] {
		for h := range alturaDe(g.cheia, x) {
			pontos[len(pontos)-1-h][x] = true
		}
		if len(g.linha) == 0 {
			continue
		}
		// Liga com a coluna anterior, para uma subida não virar pontos soltos.
		h, antes := alturaDe(g.linha, x), alturaDe(g.linha, max(0, x-1))
		for y := max(1, min(h, antes)); y <= max(h, antes); y++ {
			pontos[len(pontos)-y][x] = true
		}
	}

	linhas := strings.Split(braille.Texto(pontos), "\n")
	for y := range linhas {
		nome := ""
		switch y {
		case 0:
			nome = maior
		case len(linhas) - 1:
			nome = "0"
		}
		linhas[y] = t.apagar(fmt.Sprintf("%*s│", margemDoEixo, nome)) + t.destacar(linhas[y])
	}
	linhas = append(linhas, strings.Repeat(" ", margemDoEixo+1)+t.apagar(g.eixo(colunas)))
	return strings.Join(linhas, "\n")
}

// valor é o da série na coluna x. Se houver mais valores do que colunas, fica o maior
// de cada uma, para um pico curto não sumir.
func (g grafico) valor(serie []float64, x, colunas int) float64 {
	n := len(serie)
	if n == 0 {
		return 0
	}
	if g.degraus || n >= colunas {
		de := x * n / colunas
		return slices.Max(serie[de:max(de+1, (x+1)*n/colunas)])
	}
	if colunas == 1 {
		return serie[0]
	}
	posicao := float64(x) * float64(n-1) / float64(colunas-1)
	i := min(int(posicao), n-1)
	resto := posicao - float64(i)
	return serie[i]*(1-resto) + serie[min(i+1, n-1)]*resto
}

// entrePontas põe um texto em cada ponta.
func entrePontas(esquerda, direita string, largura int) string {
	meio := largura - lipgloss.Width(esquerda) - lipgloss.Width(direita)
	if meio < 1 {
		return cortar(direita, largura)
	}
	return esquerda + strings.Repeat(" ", meio) + direita
}
