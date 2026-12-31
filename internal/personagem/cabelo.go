package personagem

import "math"

// O cabelo é preto como o fundo, então o que se vê são os reflexos: lascas de
// luz que seguem os fios.

// leque é uma família de fios. Só alguns são desenhados à mão (as guias); os
// outros são calculados entre duas guias vizinhas.
type leque [][]ponto

func novoLeque(guias ...[]ponto) leque {
	l := make(leque, len(guias))
	for i, g := range guias {
		l[i] = curva(g...)
	}
	return l
}

// fio devolve um fio do leque. A posição vai de 0 (primeira guia) a 1 (última) e
// pode mudar ao longo do comprimento s, o que faz os fios se juntarem na ponta.
func (l leque) fio(posicao func(s float64) float64) []ponto {
	p := make([]ponto, len(l[0]))
	for k := range p {
		s := float64(k) / float64(len(p)-1)
		x := max(0, min(1, posicao(s))) * float64(len(l)-1)
		i := min(int(x), len(l)-2)
		p[k] = misturar(l[i][k], l[i+1][k], x-float64(i))
	}
	return p
}

func sempre(posicao float64) func(float64) float64 {
	return func(float64) float64 { return posicao }
}

// reflexo é uma lasca de luz sobre o trecho de um fio, entre as frações de e ate.
type reflexo struct {
	posicao, de, ate float64
	forma            perfil
}

// Força do vento: quanto a ponta do fio sai do lugar.
const (
	forcaLongo  = 11
	forcaFranja = 3
)

// longo é o cabelo que sai do topo da cabeça e voa para a direita.
var longo = novoLeque(
	[]ponto{{108, 10}, {130, 14}, {149, 27}, {174, 34}, {203, 27}, {232, 28}},
	[]ponto{{108, 11}, {126, 23}, {143, 43}, {168, 56}, {199, 53}, {230, 60}},
	[]ponto{{107, 12}, {120, 33}, {133, 59}, {156, 77}, {188, 78}, {220, 87}},
	[]ponto{{106, 13}, {114, 40}, {120, 71}, {141, 93}, {173, 98}, {207, 108}},
	[]ponto{{105, 14}, {108, 44}, {108, 77}, {120, 103}, {148, 114}, {181, 122}},
	[]ponto{{104, 14}, {104, 46}, {99, 78}, {102, 104}, {118, 119}, {147, 130}},
)

// reflexosLongos tem uma lista por mecha. Aqui a posição é a distância até o
// centro da mecha, de -1 a 1.
var reflexosLongos = [][]reflexo{
	{{-1, 0.08, 0.42, folha(1.6)}, {0, 0.24, 0.5, farpa(4.4)}, {0.5, 0.58, 1, folha(2.4)}},
	{{-0.7, 0.18, 0.38, farpa(3.2)}, {0.3, 0.4, 0.62, folha(1.5)}, {-0.1, 0.56, 0.9, folha(4.6)}},
	{{0.2, 0.22, 0.48, farpa(4.6)}, {-0.6, 0.44, 0.66, folha(1.5)}, {0.1, 0.7, 1, folha(3)}},
	{{-0.5, 0.2, 0.36, folha(1.6)}, {0.4, 0.28, 0.54, farpa(4)}, {-0.1, 0.52, 0.86, folha(4.8)}},
	{{0.3, 0.26, 0.5, farpa(4.2)}, {-0.5, 0.48, 0.7, folha(1.5)}, {0.1, 0.66, 1, folha(3.2)}},
	{{-0.4, 0.26, 0.46, folha(2.6)}, {0.5, 0.4, 0.62, folha(1.5)}, {0, 0.56, 0.94, folha(4)}},
	{{0.6, 0.36, 0.6, folha(2.8)}, {-0.2, 0.58, 0.96, folha(2.2)}},
}

// reflexosNuca ficam logo atrás do rosto, onde as mechas ainda estão juntas.
// Aqui a posição é no leque inteiro.
var reflexosNuca = []reflexo{
	{0.1, 0.1, 0.26, folha(2.6)}, {0.24, 0.05, 0.22, folha(1.4)}, {0.36, 0.13, 0.3, farpa(3.6)},
	{0.5, 0.08, 0.24, folha(1.4)}, {0.62, 0.16, 0.33, folha(3)}, {0.74, 0.1, 0.3, folha(1.4)},
	{0.86, 0.2, 0.38, farpa(3.2)},
}

func desenharCabeloLongo(t *tela, v vento) {
	mechas := float64(len(reflexosLongos))
	for m, reflexos := range reflexosLongos {
		centro := (float64(m) + 0.5) / mechas
		// As bordas da mecha se fecham na ponta, o que a deixa afiada.
		fio := func(distancia float64) []ponto {
			return v.soprar(longo.fio(func(s float64) float64 {
				return centro + distancia/(2*mechas)*(1-math.Pow(s, 2.2))
			}), 3*centro, forcaLongo)
		}
		t.poligono(escuro, contorno(fio(-1.3), fio(1.3))...) // cobre a mecha de trás
		for _, r := range reflexos {
			t.traco(r.forma, claro, trecho(fio(r.posicao), r.de, r.ate)...)
		}
	}
	for _, r := range reflexosNuca {
		fio := v.soprar(longo.fio(sempre(r.posicao)), 3*r.posicao, forcaLongo)
		t.traco(r.forma, claro, trecho(fio, r.de, r.ate)...)
	}
}

// topo é o cabelo que desce do redemoinho até a franja.
var topo = novoLeque(
	[]ponto{{96, 6}, {70, 5}, {50, 16}, {39, 34}, {36, 50}},
	[]ponto{{97, 6}, {76, 10}, {59, 24}, {50, 38}, {50, 50}},
	[]ponto{{98, 6}, {84, 14}, {71, 29}, {65, 42}, {67, 54}},
	[]ponto{{99, 6}, {93, 18}, {85, 34}, {82, 47}, {86, 59}},
	[]ponto{{100, 6}, {104, 20}, {102, 40}, {99, 55}, {101, 70}},
)

var reflexosTopo = []reflexo{
	{0.02, 0.22, 0.66, folha(1.6)}, {0.11, 0.38, 0.62, farpa(4)}, {0.2, 0.08, 0.42, folha(1.4)},
	{0.3, 0.3, 0.62, folha(3.4)}, {0.41, 0.46, 0.66, folha(1.4)}, {0.5, 0.1, 0.46, folha(1.4)},
	{0.6, 0.36, 0.66, farpa(3.8)}, {0.73, 0.16, 0.44, folha(1.4)}, {0.82, 0.42, 0.68, folha(3)},
	{0.95, 0.24, 0.62, folha(1.6)},
}

// sombraDoCabelo cobre o topo da testa e a lateral do rosto.
var sombraDoCabelo = []ponto{
	{36, 40}, {42, 20}, {64, 4}, {96, 2}, {112, 20}, {112, 104}, {101, 98},
	{99, 84}, {102, 66}, {99, 55}, {84, 50}, {66, 45}, {54, 41}, {44, 39},
}

// franja são as pontas que caem sobre a testa. A última desce ao lado do rosto.
var franja = []struct{ esquerda, direita, ponta ponto }{
	{ponto{36, 35}, ponto{46.5, 37}, ponto{45.5, 49}},
	{ponto{44, 36}, ponto{53, 38}, ponto{54, 46.5}},
	{ponto{50, 37}, ponto{61, 41}, ponto{63.5, 61}},
	{ponto{58, 40}, ponto{66, 43}, ponto{69, 52}},
	{ponto{63, 42}, ponto{74.5, 46}, ponto{78.5, 57}},
	{ponto{71.5, 45}, ponto{80, 48}, ponto{84.5, 53.5}},
	{ponto{77, 46}, ponto{89, 50}, ponto{94, 60.5}},
	{ponto{86, 48}, ponto{97, 52}, ponto{100, 58}},
	{ponto{94, 50}, ponto{110, 58}, ponto{102, 82}},
}

func desenharFranja(t *tela, v vento) {
	t.poligono(escuro, sombraDoCabelo...)
	for i, f := range franja {
		balanco := forcaFranja * (v.onda(0.8, 0.8*float64(i)) + v.rajada() - 0.5)
		ponta := ponto{f.ponta.x + balanco, f.ponta.y - 0.4*balanco}
		lado := func(raiz ponto, abre float64) []ponto {
			meio := misturar(raiz, ponta, 0.5)
			meio.x += abre - 0.2*balanco
			return curva(raiz, meio, ponta)
		}
		t.poligono(escuro, contorno(lado(f.esquerda, -0.8), lado(f.direita, 0.6))...)
	}
	for _, r := range reflexosTopo {
		fio := v.soprar(topo.fio(sempre(r.posicao)), 5*r.posicao, forcaFranja)
		t.traco(r.forma, claro, trecho(fio, r.de, r.ate)...)
	}
}
