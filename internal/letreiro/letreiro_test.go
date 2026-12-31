package letreiro

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTamanho(t *testing.T) {
	linhas := strings.Split(Escrever("Olá você"), "\n")
	if len(linhas) != 2 {
		t.Fatalf("%d linhas, quer 2", len(linhas))
	}
	for i, l := range linhas {
		if n := utf8.RuneCountInString(l); n != 8*3 {
			t.Errorf("linha %d: %d colunas, quer 3 por letra", i, n)
		}
	}
}

func TestCadaLetraTemSeuDesenho(t *testing.T) {
	dona := map[letra]rune{}
	for r, desenho := range letras {
		if outra, repetida := dona[desenho]; repetida {
			t.Errorf("%q e %q têm o mesmo desenho", r, outra)
		}
		dona[desenho] = r
	}
}

func TestLetraDesconhecidaAparece(t *testing.T) {
	if Escrever("a@b") != Escrever("a□b") {
		t.Error("uma letra sem desenho deveria virar um quadrado, e não sumir")
	}
}
