package menu

import (
	"math"
	"strings"
	"time"

	"herbus/internal/personagem"
)

// Duração das transições, em quadros da animação. Elas nunca atrasam o teclado: o
// estado muda na hora, e só o desenho leva um tempo para acompanhar.
const (
	quadrosTroca    = int(400 * time.Millisecond / intervalo)  // de tela, cor ou fonte
	quadrosHumor    = int(500 * time.Millisecond / intervalo)  // de uma expressão para outra
	quadrosDormir   = int(1500 * time.Millisecond / intervalo) // o sono chega devagar
	letrasPorQuadro = 2                                        // ao digitar a fala
)

// transicoes guarda de onde cada mudança partiu e em que quadro ela começou.
type transicoes struct {
	telaAntes  *modelo // nil se nada mudou ainda
	inicioTela int

	humorAntes  personagem.Humor
	inicioHumor int

	inicioFala int
}

// animar compara o modelo com o de antes do evento e inicia as transições do que mudou.
func (m modelo) animar(antes modelo) modelo {
	if m.atual != antes.atual || m.cfg != antes.cfg {
		antes.telaAntes = nil // só o último passo interessa
		m.telaAntes, m.inicioTela = &antes, m.quadro
	}
	humorAntes, falaAntes := antes.reacao()
	humor, fala := m.reacao()
	if humor != humorAntes {
		m = m.mudarHumor(humorAntes, humor)
	}
	if fala != falaAntes {
		m.inicioFala = m.quadro
	}
	return m
}

// mudarHumor começa a ir para a expressão nova. Se a mudança anterior ainda estava no
// meio, continua com os olhos na mesma abertura, para o rosto não pular.
func (m modelo) mudarHumor(antes, novo personagem.Humor) modelo {
	feito := m.mudanca(antes)
	if feito >= 0.5 {
		m.humorAntes, feito = antes, 1-feito
	}
	m.inicioHumor = m.quadro - int(math.Round(feito*float64(quadrosAte(novo))))
	return m
}

func quadrosAte(h personagem.Humor) int {
	if h == personagem.Dormindo {
		return quadrosDormir
	}
	return quadrosHumor
}

// mudanca vai de 0 a 1 enquanto o rosto chega à expressão.
func (m modelo) mudanca(h personagem.Humor) float64 {
	return min(1, float64(m.quadro-m.inicioHumor)/float64(quadrosAte(h)))
}

// cena é como a personagem aparece em um quadro.
type cena struct {
	rosto personagem.Rosto
	fala  string
}

// cenaAtual aplica as transições da personagem: o rosto muda aos poucos, enquanto a
// fala é digitada.
func (m modelo) cenaAtual() cena {
	humor, fala := m.reacao()
	c := cena{rosto: personagem.Rosto{Humor: humor, Antes: m.humorAntes, Mudanca: m.mudanca(humor), Fechando: m.piscada()}}
	letras := []rune(fala)
	c.fala = string(letras[:min(len(letras), (m.quadro-m.inicioFala)*letrasPorQuadro)])
	return c
}

// varrer troca a tela antiga pela nova, de cima para baixo.
func (m modelo) varrer(nova string, c cena) string {
	passados := m.quadro - m.inicioTela + 1
	if m.telaAntes == nil || passados >= quadrosTroca {
		return nova
	}
	antes := *m.telaAntes
	antes.quadro, antes.largura, antes.altura = m.quadro, m.largura, m.altura
	velhas := strings.Split(antes.desenhar(c), "\n")
	linhas := strings.Split(nova, "\n")
	for len(linhas) < len(velhas) {
		linhas = append(linhas, "")
	}

	// Começa rápido e termina devagar.
	falta := 1 - float64(passados)/float64(quadrosTroca)
	corte := int(math.Round(float64(m.altura) * (1 - falta*falta)))
	for y := corte; y < len(linhas); y++ {
		linhas[y] = ""
		if y < len(velhas) {
			linhas[y] = velhas[y]
		}
	}
	return strings.Join(linhas, "\n")
}
