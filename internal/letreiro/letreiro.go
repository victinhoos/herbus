// Package letreiro escreve textos com pontos, como um painel de LED.
//
// O tamanho da fonte pertence ao terminal, e um programa não consegue mudá-lo.
// A saída é desenhar as letras: cada uma ocupa 3 colunas por 2 linhas.
package letreiro

import (
	"strings"

	"herbus/internal/braille"
)

const (
	larguraDaLetra = 5
	alturaDaLetra  = 7

	desconhecida = '□' // aparece no lugar de uma letra que não está nas folhas
)

// letra é o desenho de um caractere, com uma linha de pontos em cada posição.
type letra [alturaDaLetra]string

var letras = lerFolhas(folhas)

func lerFolhas(folhas []string) map[rune]letra {
	var espaco letra
	for y := range espaco {
		espaco[y] = strings.Repeat(".", larguraDaLetra)
	}
	lidas := map[rune]letra{' ': espaco}
	for _, folha := range folhas {
		linhas := strings.Split(strings.Trim(folha, "\n"), "\n")
		for i, nome := range strings.Fields(linhas[0]) {
			inicio := i * (larguraDaLetra + 1) // uma coluna separa cada desenho
			var l letra
			for y := range l {
				l[y] = linhas[y+1][inicio : inicio+larguraDaLetra]
			}
			lidas[[]rune(nome)[0]] = l
		}
	}
	return lidas
}

// Conhece diz se todas as letras do texto têm desenho.
func Conhece(texto string) bool {
	for _, r := range texto {
		if _, existe := letras[r]; !existe {
			return false
		}
	}
	return true
}

// Escrever devolve o texto desenhado em duas linhas de caracteres braille. Elas têm
// 8 pontos de altura, e o que sobra separa este texto do que vier embaixo.
func Escrever(texto string) string {
	pontos := make([][]bool, alturaDaLetra)
	for _, r := range texto {
		l, existe := letras[r]
		if !existe {
			l = letras[desconhecida]
		}
		for y, linha := range l {
			for _, c := range linha + "." { // o ponto a mais separa uma letra da outra
				pontos[y] = append(pontos[y], c == '#')
			}
		}
	}
	return braille.Texto(pontos)
}
