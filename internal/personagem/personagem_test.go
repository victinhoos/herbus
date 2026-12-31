package personagem

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCadaHumorTemDesenhoETextoProprios(t *testing.T) {
	for _, linhas := range []int{13, 16, 24, 45} {
		vistos := map[string]Humor{}
		for h := range totalHumores {
			arte := Desenhar(Parada(h), 0, 200, linhas)
			if outro, ok := vistos[arte]; ok {
				t.Errorf("com %d linhas, %v e %v são iguais", linhas, h, outro)
			}
			vistos[arte] = h
			if h.String() == "" || h.Situacao() == "" || h.Fala() == "" {
				t.Errorf("humor %d está sem texto", h)
			}
		}
	}
}

func TestNuncaPassaDoEspaco(t *testing.T) {
	for linhas := range 60 {
		t.Run(fmt.Sprintf("%d linhas", linhas), func(t *testing.T) {
			t.Parallel() // são muitos tamanhos: cada altura roda em paralelo
			for colunas := range 130 {
				arte := Desenhar(Parada(Neutra), 0, colunas, linhas)
				if arte == "" {
					continue
				}
				l := strings.Split(arte, "\n")
				if w := utf8.RuneCountInString(l[0]); len(l) > linhas || w > colunas {
					t.Fatalf("arte %dx%d não cabe em %dx%d", w, len(l), colunas, linhas)
				}
			}
		})
	}
}

func TestPiscar(t *testing.T) {
	for h := range totalHumores {
		piscando := Parada(h)
		piscando.Fechando = 1
		mudou := Desenhar(Parada(h), 0, 200, 16) != Desenhar(piscando, 0, 200, 16)
		if quer := !expressoes[h].olhosFechados; mudou != quer {
			t.Errorf("%v: piscar mudou o desenho = %v, quer %v", h, mudou, quer)
		}
	}
}

// O vento mexe no cabelo, mas não pode deformar o rosto.
func TestVentoSoMexeNoCabelo(t *testing.T) {
	const colunas, linhas = 111, 16
	antes, depois := Desenhar(Parada(Neutra), 0, colunas, linhas), Desenhar(Parada(Neutra), 1, colunas, linhas)
	if antes == depois {
		t.Fatal("o cabelo deveria ter balançado")
	}
	// Da linha dos olhos ao queixo, à esquerda do cabelo.
	rosto := func(arte string) (trecho []string) {
		for _, l := range strings.Split(arte, "\n")[7:15] {
			trecho = append(trecho, string([]rune(l)[:26]))
		}
		return trecho
	}
	a, d := rosto(antes), rosto(depois)
	for i := range a {
		if a[i] != d[i] {
			t.Errorf("linha %d do rosto mudou com o vento:\n%s\n%s", i+7, a[i], d[i])
		}
	}
}

func BenchmarkDesenhar(b *testing.B) {
	for i := range b.N {
		Desenhar(Parada(Neutra), float64(i)/10, 160, 60)
	}
}

// A mudança parte exatamente do rosto antigo, chega exatamente no novo e passa por
// desenhos que não são nenhum dos dois.
func TestMudarDeExpressao(t *testing.T) {
	desenho := func(r Rosto) string { return Desenhar(r, 0, 200, 40) }
	for a := range totalHumores {
		for b := range totalHumores {
			if a == b {
				continue
			}
			velho, novo := desenho(Parada(a)), desenho(Parada(b))
			if desenho(Rosto{Humor: b, Antes: a}) != velho || desenho(Rosto{Humor: b, Antes: a, Mudanca: 1}) != novo {
				t.Errorf("%v → %v: as pontas deveriam ser iguais às expressões paradas", a, b)
			}
			passos := map[string]bool{velho: true, novo: true}
			for _, f := range []float64{0.2, 0.35, 0.65, 0.8} {
				passos[desenho(Rosto{Humor: b, Antes: a, Mudanca: f})] = true
			}
			if len(passos) < 5 {
				t.Errorf("%v → %v: só %d desenhos diferentes", a, b, len(passos))
			}
		}
	}
}
