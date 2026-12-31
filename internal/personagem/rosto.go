package personagem

// O rosto está virado para a esquerda e tombado sobre o ombro. As medidas vêm de
// uma cabeça em perspectiva: por isso o olho de longe é mais estreito, e o nariz
// e a boca ficam deslocados para o mesmo lado que ele.

// contornoDoRosto começa na testa, desce pelo lado de longe até o queixo e volta
// pelo maxilar. O topo e a direita ficam escondidos pelo cabelo.
var contornoDoRosto = curva(
	ponto{70, 20}, ponto{54, 24}, ponto{47, 33}, ponto{44, 43}, ponto{43, 52}, ponto{42.2, 60}, ponto{42.4, 68},
	ponto{44, 77}, ponto{46.2, 86}, ponto{49, 95}, ponto{52.4, 102.4}, ponto{56.4, 107.2}, ponto{61.4, 108.4},
	ponto{67.4, 106.6}, ponto{80, 100.4}, ponto{92, 92}, ponto{102, 82}, ponto{108, 60}, ponto{104, 30}, ponto{70, 20},
)

var (
	pescoco   = []ponto{{69, 114}, {101, 97.6}, {104, 115}, {100, 128}, {90, 141}, {82, 132}}
	golaFina  = curva(ponto{86, 148}, ponto{97, 137}, ponto{109, 126})
	golaLarga = curva(ponto{89, 153}, ponto{102, 140}, ponto{116, 127})
	nariz     = curva(ponto{50.4, 80.2}, ponto{53, 82}, ponto{56, 81.8})
)

// plano é uma parte do rosto vista em perspectiva: u anda para o lado, de -1 a
// 1, e v desce. O mesmo desenho serve para os dois olhos, cada um no seu plano.
type plano struct{ centro, u, v ponto }

var (
	olhoPerto = plano{ponto{81, 67}, ponto{13.4, 3.4}, ponto{-0.17, 1}}    // u vai do nariz para fora
	olhoLonge = plano{ponto{50.4, 58.6}, ponto{-5, -2.6}, ponto{-0.17, 1}} // u vai do nariz para fora
	boca      = plano{ponto{55.6, 90.8}, ponto{5.8, 1.5}, ponto{-0.17, 1}} // u vai do lado de longe ao de perto
)

// linha leva uma curva desenhada no plano para as coordenadas do modelo.
func (p plano) linha(pontos ...ponto) []ponto {
	saida := make([]ponto, len(pontos))
	for i, q := range pontos {
		saida[i] = ponto{
			p.centro.x + q.x*p.u.x + q.y*p.v.x,
			p.centro.y + q.x*p.u.y + q.y*p.v.y,
		}
	}
	return curva(saida...)
}

// esquerda diz em que sentido de u fica a esquerda da tela: os olhos têm o u
// espelhado um em relação ao outro.
func (p plano) esquerda() float64 {
	if p.u.x > 0 {
		return -1
	}
	return 1
}

func desenharPele(t *tela) {
	t.poligono(claro, pescoco...)
	t.traco(folha(2.4), claro, golaFina...)
	t.traco(folha(3.4), claro, golaLarga...)
	t.poligono(claro, contornoDoRosto...)
}

func desenharRosto(t *tela, h Humor, piscando bool, segundos float64) {
	e := expressoes[h]
	olho := e.olho
	if piscando && !e.olhosFechados {
		olho = olhoFechado
	}
	for _, lado := range []plano{olhoPerto, olhoLonge} {
		olho(t, lado)
		if e.sobrancelha != nil {
			t.traco(folha(2.6), escuro, lado.linha(e.sobrancelha...)...)
		}
	}
	t.traco(afina(1.8, 0.4), escuro, nariz...)
	e.boca(t)
	if e.detalhe != nil {
		e.detalhe(t, segundos)
	}
}
