package menu

import (
	"time"

	"herbus/internal/personagem"
)

const (
	quadrosMomento = int(2500 * time.Millisecond / intervalo) // duração de um comentário
	quadrosTedio   = int(20 * time.Second / intervalo)        // sem teclas, ela estranha
	quadrosSono    = int(30 * time.Second / intervalo)        // e depois dorme
)

// momento é uma reação rápida ao que acabou de acontecer. Ela some sozinha ou na
// próxima tecla.
type momento struct {
	humorDoMomento personagem.Humor
	falaDoMomento  string
	fimDoMomento   int // quadro
}

func (m modelo) comentar(h personagem.Humor, fala string) modelo {
	m.momento = momento{h, fala, m.quadro + quadrosMomento}
	return m
}

func (m modelo) comentando() bool { return m.quadro < m.fimDoMomento }

// dormindo não vale na galeria nem em um teste, que pode ser longo e não pede teclas.
func (m modelo) dormindo() bool {
	return m.semTeclasPor(quadrosSono) && !m.comentando()
}

func (m modelo) semTeclasPor(quadros int) bool {
	return m.atual != telaExpressoes && m.atual != telaTeste && m.quadro-m.ultimaTecla >= quadros
}

// acordar é o susto de quem dormia. Um aviso ou uma pergunta são mais importantes.
func (m modelo) acordar() modelo {
	if m.aviso != "" || m.apagando || m.confirmando || m.comentando() {
		return m
	}
	return m.comentar(personagem.Assustada, "Opa! Eu não estava dormindo!")
}
