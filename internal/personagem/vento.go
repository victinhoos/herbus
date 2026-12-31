package personagem

import "math"

// vento move o cabelo.
type vento struct{ segundos float64 }

const (
	ondasPorFio     = 1.1
	ondasPorSegundo = 0.45
)

// rajada varia devagar entre 0 (calmaria) e 1 (vento forte).
func (v vento) rajada() float64 {
	return 0.5 + 0.32*math.Sin(v.segundos*0.8) + 0.18*math.Sin(v.segundos*1.9+1)
}

// onda é o balanço, entre -1 e 1, na posição s de um fio (0 = raiz, 1 = ponta).
// Ela viaja da raiz para a ponta, como em uma bandeira. O atraso desencontra
// as mechas, para que não se movam todas juntas.
func (v vento) onda(s, atraso float64) float64 {
	fase := 2*math.Pi*(ondasPorFio*s-ondasPorSegundo*v.segundos) + atraso
	return 0.77*math.Sin(fase) + 0.23*math.Sin(2.3*fase+1)
}

// soprar desloca um fio. A raiz fica presa e o balanço cresce até a ponta.
func (v vento) soprar(fio []ponto, atraso, forca float64) []ponto {
	saida := make([]ponto, len(fio))
	r := v.rajada()
	for i, p := range fio {
		s := float64(i) / float64(len(fio)-1)
		peso := forca * math.Pow(s, 1.25)
		saida[i] = ponto{
			p.x + peso*0.5*(r-0.5),
			p.y + peso*(v.onda(s, atraso)*(0.65+0.5*r)-1.1*(r-0.5)),
		}
	}
	return saida
}
