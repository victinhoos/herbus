package personagem

// Rosto é como a personagem está em um instante, que pode ser no meio de uma mudança
// de expressão.
type Rosto struct {
	Humor    Humor
	Antes    Humor   // de onde a mudança partiu
	Mudanca  float64 // de 0, ainda no Antes, a 1, já no Humor
	Fechando float64 // piscada: de 0, olhos normais, a 1, fechados
}

// Parada é o rosto de quem já chegou a uma expressão.
func Parada(h Humor) Rosto { return Rosto{Humor: h, Antes: h, Mudanca: 1} }

// desenharRosto muda cada parte do seu jeito: a boca e as sobrancelhas deslizam de uma
// forma para a outra, e os olhos fecham na antiga e abrem na nova.
func desenharRosto(t *tela, r Rosto, segundos float64) {
	antes, depois := &expressoes[r.Antes], &expressoes[r.Humor]
	mudanca := max(0, min(1, r.Mudanca))
	noOlho, abertura := depois, 2*mudanca-1
	if mudanca < 0.5 {
		noOlho, abertura = antes, 1-2*mudanca
	}
	if !noOlho.olhosFechados {
		abertura = min(abertura, 1-r.Fechando)
	}
	suave := mudanca * mudanca * (3 - 2*mudanca) // começa e termina devagar

	for _, lado := range []plano{olhoPerto, olhoLonge} {
		noOlho.olho(t, lado, abertura)
		desenharSobrancelha(t, lado, antes.sobrancelha, depois.sobrancelha, suave)
	}
	t.traco(afina(1.8, 0.4), escuro, nariz...)
	desenharBoca(t, antes.boca, depois.boca, suave)
	if noOlho.detalhe != nil {
		noOlho.detalhe(t, segundos)
	}
}

// desenharSobrancelha engrossa ou afina a que só existe em uma das expressões.
func desenharSobrancelha(t *tela, lado plano, a, b []ponto, f float64) {
	const minima = 0.3 // mais fina que isso, some
	grossura := 1.0
	switch {
	case a == nil && b == nil:
		return
	case a == nil:
		a, grossura = b, f
	case b == nil:
		b, grossura = a, 1-f
	}
	if grossura >= minima {
		t.traco(folha(2.6*grossura), escuro, lado.linha(entre(a, b, f)...)...)
	}
}

// formaDaBoca é um risco, com o lábio de baixo separado, ou uma boca aberta. A aberta
// tem sete pontos: canto, meio de cima, canto, três embaixo e o primeiro de novo.
type formaDaBoca struct {
	aberta bool
	pontos []ponto
}

func labios(p ...ponto) formaDaBoca     { return formaDaBoca{false, p} }
func bocaAberta(p ...ponto) formaDaBoca { return formaDaBoca{true, p} }

// bordas são as linhas de cima e de baixo. No risco, elas são a mesma.
func (b formaDaBoca) bordas() (cima, baixo []ponto) {
	if !b.aberta {
		return b.pontos, b.pontos
	}
	p := b.pontos
	return p[:3], []ponto{p[6], p[5], p[4], p[3], p[2]}
}

// labio diz quanto do risco aparece.
func (b formaDaBoca) labio() float64 {
	if b.aberta {
		return 0
	}
	return 1
}

func desenharBoca(t *tela, a, b formaDaBoca, f float64) {
	if f <= 0 {
		b = a
	}
	labioDeBaixo := func() {
		t.traco(afina(1.8, 0.4), escuro, boca.linha(ponto{-0.3, 6.2}, ponto{0.5, 6.2})...)
	}
	if f <= 0 || f >= 1 {
		if b.aberta {
			t.poligono(escuro, boca.linha(b.pontos...)...)
			return
		}
		t.traco(afina(2.4, 0.8), escuro, boca.linha(b.pontos...)...)
		labioDeBaixo()
		return
	}
	cimaA, baixoA := a.bordas()
	cimaB, baixoB := b.bordas()
	cima := entre(repartir(boca.linha(cimaA...)), repartir(boca.linha(cimaB...)), f)
	baixo := entre(repartir(boca.linha(baixoA...)), repartir(boca.linha(baixoB...)), f)
	t.poligono(escuro, contorno(cima, baixo)...)
	labio := a.labio() + (b.labio()-a.labio())*f
	t.traco(afina(2.4*labio, 0.8*labio), escuro, cima...)
	if labio > 0.7 { // antes disso, a boca aberta ainda ocupa esse lugar
		labioDeBaixo()
	}
}

// repartir devolve o caminho com um número fixo de pontos, para dois caminhos
// diferentes poderem ser misturados.
func repartir(p []ponto) []ponto {
	const partes = 24
	saida := make([]ponto, partes+1)
	for i := range saida {
		onde := float64(i) / partes * float64(len(p)-1)
		j := min(int(onde), len(p)-2)
		saida[i] = misturar(p[j], p[j+1], onde-float64(j))
	}
	return saida
}

// entre mistura dois caminhos com a mesma quantidade de pontos.
func entre(a, b []ponto, f float64) []ponto {
	switch {
	case f <= 0:
		return a
	case f >= 1:
		return b
	}
	saida := make([]ponto, len(a))
	for i := range a {
		saida[i] = misturar(a[i], b[i], f)
	}
	return saida
}
