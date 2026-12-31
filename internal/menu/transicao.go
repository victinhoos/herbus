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
	quadrosTroca    = int(400 * time.Millisecond / intervalo) // de tela, cor ou fonte
	quadrosHumor    = int(200 * time.Millisecond / intervalo) // olhos fechados ao mudar de expressão
	letrasPorQuadro = 2                                       // ao digitar a fala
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
		m.humorAntes, m.inicioHumor = humorAntes, m.quadro
	}
	if fala != falaAntes {
		m.inicioFala = m.quadro
	}
	return m
}

// cena é como a personagem aparece em um quadro.
type cena struct {
	humor    personagem.Humor
	piscando bool
	fala     string
}

// cenaAtual aplica as transições da personagem: ela fecha os olhos com a expressão
// antiga e abre com a nova, enquanto a fala é digitada.
func (m modelo) cenaAtual() cena {
	humor, fala := m.reacao()
	c := cena{humor, m.piscando(), fala}
	if passados := m.quadro - m.inicioHumor; passados < quadrosHumor {
		c.piscando = true
		if passados < quadrosHumor/2 {
			c.humor = m.humorAntes
		}
	}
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
