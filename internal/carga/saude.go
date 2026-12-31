package carga

import "time"

// Saude diz como a API está aguentando o teste.
type Saude int

const (
	Comecando Saude = iota // ainda não dá para dizer
	Bem                    // responde rápido e sem erros
	ComErros               // poucos
	Lenta                  // desde o começo
	Piorou                 // bem mais lenta do que no começo: sinal de gargalo
	Gargalo                // as requisições se acumulam mais rápido do que ela responde
	MuitosErros
	Caiu // parou de responder
	Muda // nunca respondeu
)

const (
	falhasDaQueda = 5 // seguidas, depois de já ter respondido
	mediaLenta    = time.Second
	vezesPior     = 3                      // em relação à média do começo
	minimoPior    = 200 * time.Millisecond // antes disso, a diferença não se nota
	tempoParaBem  = 3 * time.Second

	segundosRecentes = 3 // tamanho da janela que mostra o agora
	rodadasIniciais  = 2 // as que servem de comparação
)

// Janela é a contagem dos últimos segundos. A média do teste inteiro esconderia uma API
// que travou depois de um bom começo.
type Janela struct {
	Concluidas int
	Erros      int
	Media      time.Duration // das que tiveram resposta
}

// Saude olha os últimos segundos durante o teste e, no fim, o teste inteiro.
func (r Resumo) Saude() Saude {
	erros, concluidas, media := r.Recente.Erros, r.Recente.Concluidas, r.Recente.Media
	if r.Acabou {
		erros, concluidas, media = r.Erros(), r.Concluidas, r.Media
	}
	switch {
	case r.Concluidas > 0 && r.Respondidas() == 0:
		return Muda
	case r.SemRespostaJa >= falhasDaQueda:
		return Caiu
	case erros > 1 && 10*erros >= concluidas: // um erro só não é motivo de susto
		return MuitosErros
	case r.Acabou && r.GargaloEm > 0:
		return Gargalo
	case !r.Acabou && r.acumulando():
		return Gargalo
	case !r.Acabou && r.piorou():
		return Piorou
	case media >= mediaLenta:
		return Lenta
	case erros > 0 && 100*erros >= concluidas:
		return ComErros
	case r.Acabou && r.Concluidas > 0, r.Respondidas() > 0 && r.Decorrido >= tempoParaBem:
		return Bem
	}
	return Comecando
}

// acumulando vale quando falta resposta de mais de uma rodada inteira.
func (r Resumo) acumulando() bool { return r.Atrasadas > r.PorSegundo }

func (r Resumo) piorou() bool {
	return r.MediaInicial > 0 && r.Recente.Media >= max(minimoPior, vezesPior*r.MediaInicial)
}

// medidor guarda o que é preciso para calcular a Janela e o começo do teste.
type medidor struct {
	baldes        [segundosRecentes]balde // um por segundo, reaproveitados em círculo
	somaInicial   time.Duration
	iniciais      int
	antesDaRodada int // disparadas até a rodada anterior
}

type balde struct {
	segundo                        int
	concluidas, erros, respondidas int
	soma                           time.Duration
}

func (m *medidor) contar(r Resultado, segundo, porSegundo int) {
	b := &m.baldes[segundo%segundosRecentes]
	if b.segundo != segundo {
		*b = balde{segundo: segundo}
	}
	b.concluidas++
	if r.Codigo == 0 || r.Codigo >= 400 {
		b.erros++
	}
	if r.Codigo == 0 {
		return
	}
	b.respondidas++
	b.soma += r.Duracao
	if r.Numero <= rodadasIniciais*porSegundo {
		m.iniciais++
		m.somaInicial += r.Duracao
	}
}

func (m *medidor) janela(segundo int) Janela {
	var j Janela
	var soma time.Duration
	respondidas := 0
	for _, b := range m.baldes {
		if b.segundo > segundo-segundosRecentes {
			j.Concluidas += b.concluidas
			j.Erros += b.erros
			respondidas += b.respondidas
			soma += b.soma
		}
	}
	if respondidas > 0 {
		j.Media = soma / time.Duration(respondidas)
	}
	return j
}

// medir completa o resumo com o que depende do momento. A trava já deve estar fechada.
func (t *Teste) medir(r *Resumo) {
	r.Decorrido = time.Since(t.inicio)
	r.Recente = t.medidor.janela(int(r.Decorrido / time.Second))
	r.Atrasadas = max(0, t.medidor.antesDaRodada-r.Concluidas-r.Interrompidas)
	if t.medidor.iniciais > 0 {
		r.MediaInicial = t.medidor.somaInicial / time.Duration(t.medidor.iniciais)
	}
}

// novaRodada confere, uma vez por segundo, se já há um gargalo.
func (t *Teste) novaRodada(disparadas int) {
	t.trava.Lock()
	defer t.trava.Unlock()
	t.medidor.antesDaRodada = disparadas
	agora := t.resumo
	t.medir(&agora)
	if t.resumo.GargaloEm == 0 && (agora.acumulando() || agora.piorou()) {
		t.resumo.GargaloEm = agora.Decorrido
	}
}
