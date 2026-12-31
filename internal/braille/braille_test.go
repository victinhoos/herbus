package braille

import (
	"strings"
	"testing"
)

func TestTexto(t *testing.T) {
	casos := []struct {
		nome, pontos, quer string
	}{
		{"coluna da esquerda", "#. #. #. #.", "⡇"},
		{"diagonal", "#... .#.. ..#. ...#", "⠑⢄"},
		{"todos acesos", "## ## ## ##", "⣿"},
		{"altura que não é múltipla de 4", ".. .. .. .. ##", "⠀\n⠉"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var pontos [][]bool
			for _, linha := range strings.Fields(c.pontos) {
				var l []bool
				for _, p := range linha {
					l = append(l, p == '#')
				}
				pontos = append(pontos, l)
			}
			if veio := Texto(pontos); veio != c.quer {
				t.Errorf("veio %q, quer %q", veio, c.quer)
			}
		})
	}
}
