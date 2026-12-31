package personagem

import "math"

const (
	claro  = true  // pele e reflexos
	escuro = false // cabelo e traços
)

// ponto é uma coordenada, com origem no canto superior esquerdo.
type ponto struct{ x, y float64 }

// misturar devolve o ponto que fica na fração f do caminho entre a e b.
func misturar(a, b ponto, f float64) ponto {
	return ponto{a.x + (b.x-a.x)*f, a.y + (b.y-a.y)*f}
}

// curva devolve uma linha suave que passa por todos os pontos (Catmull-Rom).
func curva(p ...ponto) []ponto {
	const passos = 10
	saida := make([]ponto, 0, (len(p)-1)*passos+1)
	em := func(i int) ponto { return p[max(0, min(i, len(p)-1))] }
	for i := range len(p) - 1 {
		a, b, c, d := em(i-1), em(i), em(i+1), em(i+2)
		for s := range passos {
			f := float64(s) / passos
			eixo := func(a, b, c, d float64) float64 {
				return 0.5 * (2*b + (c-a)*f + (2*a-5*b+4*c-d)*f*f + (3*b-a-3*c+d)*f*f*f)
			}
			saida = append(saida, ponto{eixo(a.x, b.x, c.x, d.x), eixo(a.y, b.y, c.y, d.y)})
		}
	}
	return append(saida, p[len(p)-1])
}

// normal é a direção perpendicular ao caminho no ponto i, com tamanho 1.
func normal(caminho []ponto, i int) ponto {
	a, b := caminho[max(0, i-1)], caminho[min(len(caminho)-1, i+1)]
	dx, dy := b.x-a.x, b.y-a.y
	tamanho := math.Hypot(dx, dy)
	if tamanho == 0 {
		return ponto{}
	}
	return ponto{-dy / tamanho, dx / tamanho}
}

// contorno fecha uma forma: vai pela linha a e volta pela linha b.
func contorno(a, b []ponto) []ponto {
	forma := make([]ponto, 0, len(a)+len(b))
	forma = append(forma, a...)
	for i := len(b) - 1; i >= 0; i-- {
		forma = append(forma, b[i])
	}
	return forma
}

// trecho devolve a parte de um caminho entre as frações de e ate.
func trecho(p []ponto, de, ate float64) []ponto {
	de, ate = max(0, de), min(1, ate)
	if ate <= de {
		return nil
	}
	n := float64(len(p) - 1)
	em := func(f float64) ponto {
		i := min(int(f*n), len(p)-2)
		return misturar(p[i], p[i+1], f*n-float64(i))
	}
	saida := []ponto{em(de)}
	for i := int(de*n) + 1; float64(i) < ate*n; i++ {
		saida = append(saida, p[i])
	}
	return append(saida, em(ate))
}

// oval devolve o contorno de uma elipse.
func oval(c ponto, rx, ry float64) []ponto {
	const lados = 24
	p := make([]ponto, lados)
	for i := range p {
		sen, cos := math.Sincos(2 * math.Pi * float64(i) / lados)
		p[i] = ponto{c.x + rx*cos, c.y + ry*sen}
	}
	return p
}

// perfil dá a espessura de um traço ao longo do caminho, de 0 (início) a 1 (fim).
type perfil func(f float64) float64

// fixo tem sempre a mesma espessura.
func fixo(espessura float64) perfil {
	return func(float64) float64 { return espessura }
}

// afina vai de uma espessura à outra.
func afina(inicio, fim float64) perfil {
	return func(f float64) float64 { return inicio + (fim-inicio)*f }
}

// folha é fina nas duas pontas e grossa no meio.
func folha(espessura float64) perfil {
	return func(f float64) float64 { return espessura * math.Sin(math.Pi*f) }
}

// farpa é fina no início, engrossa devagar e termina em um corte rápido.
func farpa(espessura float64) perfil {
	return func(f float64) float64 { return espessura * min(f/0.75, (1-f)/0.25) }
}
