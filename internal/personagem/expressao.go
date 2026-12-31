package personagem

import "math"

// expressao diz como cada parte do rosto fica em um humor. Guardar funções em
// uma tabela evita um switch enorme: para criar um humor, basta uma linha nova.
type expressao struct {
	olho          func(t *tela, lado plano)
	olhosFechados bool    // já estão fechados, então ela não pisca
	sobrancelha   []ponto // no plano do olho; nil quando a franja esconde
	boca          func(t *tela)
	detalhe       func(t *tela, segundos float64) // Zz, gota, lágrima...
}

var expressoes = [totalHumores]expressao{
	Neutra: {
		olho: olhoAberto(4, 6.8),
		boca: labios(ponto{-1, -0.4}, ponto{-0.2, 0.5}, ponto{1, 0}),
	},
	Dormindo: {
		olho:          olhoFechado,
		olhosFechados: true,
		boca:          labios(ponto{-0.5, 0}, ponto{0.1, 0.6}, ponto{0.7, 0}),
		detalhe:       zzz,
	},
	Focada: {
		olho:        olhoAberto(2.2, 6.2),
		sobrancelha: []ponto{{-0.98, -3.8}, {-0.5, -6.2}, {0.15, -7.8}},
		boca:        labios(ponto{-0.9, 0.8}, ponto{0.1, 0.6}, ponto{1.2, -1.4}),
	},
	Feliz: {
		olho:          olhoSorrindo,
		olhosFechados: true,
		boca:          bocaAberta(ponto{-1, -1}, ponto{0.1, 0.6}, ponto{1.4, -1.6}, ponto{1, 3}, ponto{0.2, 5.4}, ponto{-0.6, 3.4}, ponto{-1, -1}),
		detalhe:       alegria,
	},
	Preocupada: {
		olho:        olhoAberto(3, 5.6),
		sobrancelha: []ponto{{-1.1, -9.6}, {-0.3, -9.2}, {0.7, -7}},
		boca:        labios(ponto{-0.9, 0.9}, ponto{-0.5, -0.9}, ponto{0, 0.9}, ponto{0.5, -0.9}, ponto{1, 0.9}),
		detalhe:     gota,
	},
	Assustada: {
		olho:    olhoArregalado,
		boca:    bocaAberta(ponto{-0.5, -1.4}, ponto{0.1, -2.4}, ponto{0.7, -1.2}, ponto{0.8, 3.4}, ponto{0.2, 6}, ponto{-0.4, 3.6}, ponto{-0.5, -1.4}),
		detalhe: exclamacao,
	},
	Triste: {
		olho:        olhoAberto(1.4, 5.4),
		sobrancelha: []ponto{{-1.15, -8}, {-0.3, -7.6}, {0.7, -5}},
		boca:        labios(ponto{-0.9, 2}, ponto{0, -0.4}, ponto{1.1, 2}),
		detalhe:     lagrima,
	},
	Morta: {
		olho:          olhoEmX,
		olhosFechados: true,
		boca:          bocaAberta(ponto{-1.1, -1}, ponto{0.1, -1.6}, ponto{1.6, -2.4}, ponto{1.5, 2.6}, ponto{0.3, 4.6}, ponto{-0.8, 2.6}, ponto{-1.1, -1}),
	},
}

// olhoAberto tem a pálpebra a uma altura acima do centro, e a íris desce até a
// outra medida. Quanto mais baixa a pálpebra, mais cansado fica o olhar.
func olhoAberto(palpebra, iris float64) func(*tela, plano) {
	return func(t *tela, lado plano) {
		// Os dois olhos miram a esquerda, onde fica o menu, e o brilho vem de lá.
		c, brilho := 0.14*lado.esquerda(), 0.3*lado.esquerda()
		t.poligono(escuro, lado.linha(ponto{c - 0.46, 1 - palpebra}, ponto{c - 0.44, 0.3 * iris}, ponto{c - 0.28, 0.8 * iris},
			ponto{c, iris}, ponto{c + 0.28, 0.8 * iris}, ponto{c + 0.44, 0.3 * iris}, ponto{c + 0.42, 1 - palpebra})...)
		t.poligono(claro, lado.linha(ponto{brilho - 0.1, 0.8}, ponto{brilho, 0}, ponto{brilho + 0.1, 1}, ponto{brilho, 2.6}, ponto{brilho - 0.1, 0.8})...)
		// Cílios.
		t.traco(afina(1.4, 5), escuro, lado.linha(ponto{-1, 1.6}, ponto{-0.72, -0.5 * palpebra}, ponto{-0.2, -palpebra},
			ponto{0.4, 0.6 - palpebra}, ponto{0.86, -0.1 * palpebra}, ponto{1.04, 1.8})...)
		cilioLongo(t, lado, ponto{0.9, 0.2}, ponto{1.2, -0.4}, ponto{1.45, -2.8})
	}
}

func olhoArregalado(t *tela, lado plano) {
	c := 0.12 * lado.esquerda()
	t.poligono(escuro, lado.linha(ponto{c - 0.3, -1.4}, ponto{c - 0.3, 2.8}, ponto{c, 4.8}, ponto{c + 0.3, 2.8},
		ponto{c + 0.3, -1.4}, ponto{c, -3.4}, ponto{c - 0.3, -1.4})...)
	t.traco(afina(1.6, 4), escuro, lado.linha(ponto{-1, 1.4}, ponto{-0.78, -4}, ponto{-0.2, -7},
		ponto{0.4, -6.4}, ponto{0.86, -2.4}, ponto{1.02, 1.6})...)
	t.traco(folha(1.8), escuro, lado.linha(ponto{-0.8, 6}, ponto{-0.1, 8}, ponto{0.7, 6})...)
}

func olhoFechado(t *tela, lado plano) {
	t.traco(afina(1.4, 4), escuro, lado.linha(ponto{-1, 0.6}, ponto{-0.5, 3.4}, ponto{0.1, 4.2}, ponto{0.7, 3.2}, ponto{1.08, 1})...)
	cilioLongo(t, lado, ponto{0.8, 3}, ponto{1.08, 4}, ponto{1.4, 4})
}

func olhoSorrindo(t *tela, lado plano) {
	t.traco(folha(5), escuro, lado.linha(ponto{-1, 4.4}, ponto{-0.6, 0}, ponto{0, -2}, ponto{0.6, -0.4}, ponto{1.1, 3.6})...)
	cilioLongo(t, lado, ponto{0.8, 1}, ponto{1.15, 0.6}, ponto{1.45, -1.2})
}

func olhoEmX(t *tela, lado plano) {
	grossura, u := 4.4, 0.56
	if lado == olhoLonge {
		grossura, u = 3, 0.8
	}
	// Um pouco abaixo do centro, para a franja não cobrir as pontas.
	t.traco(fixo(grossura), escuro, lado.linha(ponto{-u, -5}, ponto{u, 9.6})...)
	t.traco(fixo(grossura), escuro, lado.linha(ponto{u, -5}, ponto{-u, 9.6})...)
}

// cilioLongo puxa o canto de fora do olho de perto. No de longe, ele passaria do
// contorno do rosto.
func cilioLongo(t *tela, lado plano, p ...ponto) {
	if lado == olhoPerto {
		t.traco(afina(2.8, 0.4), escuro, lado.linha(p...)...)
	}
}

func labios(p ...ponto) func(*tela) {
	return func(t *tela) {
		t.traco(afina(2.4, 0.8), escuro, boca.linha(p...)...)
		t.traco(afina(1.8, 0.4), escuro, boca.linha(ponto{-0.3, 6.2}, ponto{0.5, 6.2})...)
	}
}

func bocaAberta(p ...ponto) func(*tela) {
	return func(t *tela) { t.poligono(escuro, boca.linha(p...)...) }
}

// Os detalhes ficam no fundo escuro, à esquerda do rosto. A exceção são os que
// aparecem na bochecha: a lágrima e o rubor.

func zzz(t *tela, segundos float64) {
	sobe := 2 * math.Sin(1.6*segundos)
	for _, z := range []struct{ x, y, lado float64 }{{35.5, 60, 5}, {30.5, 47, 6.5}, {25, 32, 8}} {
		a, b := ponto{z.x, z.y + sobe}, ponto{z.x + z.lado, z.y + sobe + z.lado}
		for _, risco := range [][2]ponto{{a, {b.x, a.y}}, {{b.x, a.y}, {a.x, b.y}}, {{a.x, b.y}, b}} {
			t.traco(fixo(1.4), claro, risco[0], risco[1])
		}
	}
}

func alegria(t *tela, segundos float64) {
	for i, c := range []ponto{{33, 50}, {29, 72}} { // estrelas que cintilam
		r := 4 + 1.6*math.Sin(4*segundos+3*float64(i))
		t.poligono(claro, ponto{c.x, c.y - 1.5*r}, ponto{c.x + 1, c.y - 1}, ponto{c.x + r, c.y}, ponto{c.x + 1, c.y + 1},
			ponto{c.x, c.y + 1.5*r}, ponto{c.x - 1, c.y + 1}, ponto{c.x - r, c.y}, ponto{c.x - 1, c.y - 1})
	}
	for i := range 3 { // rubor
		x := 79 + 5.5*float64(i)
		t.traco(afina(1.4, 0.6), escuro, ponto{x, 80}, ponto{x - 2.4, 84.5})
	}
}

func gota(t *tela, segundos float64) {
	pingo(t, claro, ponto{34, 52 + 2*math.Sin(2*segundos)}, 4)
}

func exclamacao(t *tela, segundos float64) {
	x := 32 + 0.8*math.Sin(18*segundos) // treme
	t.poligono(claro, ponto{x - 2.6, 40}, ponto{x + 2.6, 40}, ponto{x + 1.2, 56}, ponto{x - 1.2, 56})
	t.poligono(claro, oval(ponto{x, 61}, 2, 2)...)
}

func lagrima(t *tela, segundos float64) {
	_, queda := math.Modf(0.4 * segundos) // de 0 a 1, e recomeça
	c := ponto{77, 80 + 12*queda}
	pingo(t, escuro, c, 3.6)
	pingo(t, claro, c, 1.8)
}

// pingo é uma gota com a ponta para cima.
func pingo(t *tela, aceso bool, c ponto, r float64) {
	t.poligono(aceso, curva(ponto{c.x, c.y - 2.2*r}, ponto{c.x + 0.8*r, c.y - 0.4*r}, ponto{c.x + 0.7*r, c.y + 0.7*r},
		ponto{c.x, c.y + r}, ponto{c.x - 0.7*r, c.y + 0.7*r}, ponto{c.x - 0.8*r, c.y - 0.4*r}, ponto{c.x, c.y - 2.2*r})...)
}
