// Package braille transforma uma grade de pontos em texto.
//
// Cada caractere braille guarda 2 pontos de largura por 4 de altura. Com eles dá
// para desenhar no terminal com muito mais detalhe do que com letras comuns.
package braille

import "strings"

// Pontos que cabem em um caractere.
const (
	Largura = 2
	Altura  = 4
)

const vazio = 0x2800 // primeiro caractere do bloco braille

// bits[y][x] é o bit do ponto (x, y) dentro do caractere.
var bits = [Altura][Largura]rune{{1, 8}, {2, 16}, {4, 32}, {64, 128}}

// Texto converte a grade, em que true é um ponto aceso. Todas as linhas dela
// precisam ter o mesmo tamanho.
func Texto(pontos [][]bool) string {
	var linhas []string
	for y := 0; y < len(pontos); y += Altura {
		var b strings.Builder
		for x := 0; x < len(pontos[0]); x += Largura {
			c := rune(vazio)
			for dy := range Altura {
				for dx := range Largura {
					if y+dy < len(pontos) && x+dx < len(pontos[0]) && pontos[y+dy][x+dx] {
						c |= bits[dy][dx]
					}
				}
			}
			b.WriteRune(c)
		}
		linhas = append(linhas, b.String())
	}
	return strings.Join(linhas, "\n")
}
