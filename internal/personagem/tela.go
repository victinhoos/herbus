package personagem

import (
	"math"
	"slices"
	"strings"
)

// tela é uma grade de pontos (true = aceso) que vira texto em braille.
//
// As formas usam sempre as coordenadas do modelo. A câmera diz qual parte do
// modelo aparece, e a escala converte para pontos, então o mesmo desenho serve
// para qualquer tamanho de terminal.
type tela struct {
	pontos [][]bool
	camera camera
	escala float64
}

// camera é a região visível do modelo.
type camera struct{ x, y, largura, altura float64 }

func novaTela(c camera, escala float64) *tela {
	t := &tela{camera: c, escala: escala, pontos: make([][]bool, int(c.altura*escala+0.01))}
	for y := range t.pontos {
		t.pontos[y] = make([]bool, int(c.largura*escala+0.01))
	}
	return t
}

func (t *tela) aceso(x, y int) bool {
	return y >= 0 && y < len(t.pontos) && x >= 0 && x < len(t.pontos[y]) && t.pontos[y][x]
}

func (t *tela) pintar(x, y int, aceso bool) {
	if y >= 0 && y < len(t.pontos) && x >= 0 && x < len(t.pontos[y]) {
		t.pontos[y][x] = aceso
	}
}

// naGrade converte uma coordenada do modelo para a grade de pontos.
func (t *tela) naGrade(p ponto) ponto {
	return ponto{(p.x - t.camera.x) * t.escala, (p.y - t.camera.y) * t.escala}
}

// poligono preenche a área cercada pelos pontos. Em cada linha da grade,
// calcula onde ela cruza as bordas e pinta entre cada par de cruzamentos.
func (t *tela) poligono(aceso bool, forma ...ponto) {
	if len(forma) < 3 {
		return
	}
	p := make([]ponto, len(forma))
	topo, base := math.Inf(1), math.Inf(-1)
	for i := range forma {
		p[i] = t.naGrade(forma[i])
		topo, base = min(topo, p[i].y), max(base, p[i].y)
	}
	var cruzamentos []float64
	for y := max(0, int(topo)); y <= min(len(t.pontos)-1, int(base)); y++ {
		meio := float64(y) + 0.5
		cruzamentos = cruzamentos[:0]
		for i, a := range p {
			b := p[(i+1)%len(p)]
			if (a.y > meio) != (b.y > meio) {
				cruzamentos = append(cruzamentos, a.x+(meio-a.y)/(b.y-a.y)*(b.x-a.x))
			}
		}
		slices.Sort(cruzamentos)
		for i := 0; i+1 < len(cruzamentos); i += 2 {
			de := max(0, int(math.Ceil(cruzamentos[i]-0.5)))
			ate := min(len(t.pontos[y])-1, int(math.Ceil(cruzamentos[i+1]-0.5))-1)
			for x := de; x <= ate; x++ {
				t.pontos[y][x] = aceso
			}
		}
	}
}

// traco desenha uma fita que segue o caminho, com a espessura dada pelo perfil.
// Uma linha fina no centro garante que ela nunca suma em escalas pequenas.
func (t *tela) traco(espessura perfil, aceso bool, caminho ...ponto) {
	if len(caminho) < 2 {
		return
	}
	ultimo := len(caminho) - 1
	a, b := make([]ponto, len(caminho)), make([]ponto, len(caminho))
	for i, p := range caminho {
		n := normal(caminho, i)
		e := espessura(float64(i)/float64(ultimo)) / 2
		a[i] = ponto{p.x + n.x*e, p.y + n.y*e}
		b[i] = ponto{p.x - n.x*e, p.y - n.y*e}
	}
	t.poligono(aceso, contorno(a, b)...)
	t.linha(aceso, caminho...)
}

// linha tem um ponto de espessura. Quando o passo dobra uma esquina, descarta o
// ponto do canto: sem isso as diagonais pareceriam mais grossas que as retas.
func (t *tela) linha(aceso bool, caminho ...ponto) {
	var anterior, pendente [2]int
	n := 0
	for i := 1; i < len(caminho); i++ {
		a, b := t.naGrade(caminho[i-1]), t.naGrade(caminho[i])
		passos := int(math.Hypot(b.x-a.x, b.y-a.y)*2) + 1
		for s := range passos + 1 {
			q := misturar(a, b, float64(s)/float64(passos))
			atual := [2]int{int(math.Floor(q.x)), int(math.Floor(q.y))}
			if n > 0 && atual == pendente {
				continue
			}
			dx, dy := atual[0]-anterior[0], atual[1]-anterior[1]
			if n > 1 && dx*dx == 1 && dy*dy == 1 {
				pendente = atual
				continue
			}
			if n > 0 {
				t.pintar(pendente[0], pendente[1], aceso)
				anterior = pendente
			}
			pendente = atual
			n++
		}
	}
	t.pintar(pendente[0], pendente[1], aceso)
}

// limpar apaga os pontos sem nenhum vizinho aceso. São sobras de traços cortados,
// que ficariam piscando soltas durante a animação.
func (t *tela) limpar() {
	for y, linha := range t.pontos {
		for x, aceso := range linha {
			if aceso && !t.temVizinho(x, y) {
				linha[x] = false
			}
		}
	}
}

func (t *tela) temVizinho(x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if (dx != 0 || dy != 0) && t.aceso(x+dx, y+dy) {
				return true
			}
		}
	}
	return false
}

// bits[y][x] é o bit do ponto (x, y) dentro de um caractere braille,
// que guarda 2x4 pontos.
var bits = [4][2]rune{{1, 8}, {2, 16}, {4, 32}, {64, 128}}

const brailleVazio = 0x2800 // primeiro caractere do bloco braille

// String converte os pontos em caracteres braille.
func (t *tela) String() string {
	var linhas []string
	for y := 0; y < len(t.pontos); y += 4 {
		var b strings.Builder
		for x := 0; x < len(t.pontos[0]); x += 2 {
			c := rune(brailleVazio)
			for dy := range 4 {
				for dx := range 2 {
					if t.aceso(x+dx, y+dy) {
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
