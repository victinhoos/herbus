package carga

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"
)

const folga = 100 * time.Millisecond // atraso que ainda é recuperado

// simultaneas é o máximo de requisições esperando resposta ao mesmo tempo. Sem ele,
// uma API travada acumularia conexões até faltar memória. Só os testes mudam.
var simultaneas = 2000

// Teste é um teste em andamento. Os métodos podem ser chamados de qualquer goroutine.
type Teste struct {
	plano  Plano
	csv    *arquivo
	parar  context.CancelFunc
	fim    chan struct{}
	inicio time.Time

	trava   sync.Mutex // protege o que vem abaixo
	resumo  Resumo
	soma    time.Duration
	medidor medidor
	tempos  []time.Duration // das que tiveram resposta, para os percentis
}

// Resumo é a contagem do teste até agora.
type Resumo struct {
	Total         int
	Concluidas    int         // com resposta ou com falha
	PorCodigo     map[int]int // o código 0 conta as que ficaram sem resposta
	SemRespostaJa int         // quantas falharam em seguida, até a mais recente
	Interrompidas int         // canceladas porque o usuário parou

	Media, Maxima time.Duration // só das que tiveram resposta
	P95, P99      time.Duration // só no fim
	MediaInicial  time.Duration // das primeiras rodadas
	Recente       Janela
	PorSegundo    int           // o que foi pedido, somando todas as requisições
	Partes        []Parte       // uma para cada requisição
	Atrasadas     int           // sem resposta depois que a rodada seguinte já saiu
	GargaloEm     time.Duration // quando o primeiro gargalo apareceu; 0 se não houve
	Decorrido     time.Duration
	Arquivo       string
	Parado        bool  // pelo usuário
	Acabou        bool  // o CSV está completo
	Erro          error // ao gravar o CSV
}

// Faltaram diz se o tempo acabou antes de todas saírem.
func (r Resumo) Faltaram() bool { return r.Acabou && !r.Parado && r.Concluidas < r.Total }

// Parte é a contagem de uma das requisições do teste.
type Parte struct {
	Nome, Metodo      string
	Concluidas, Erros int
	Media             time.Duration // das que tiveram resposta
	respondidas       int
	soma              time.Duration
}

func (p *Parte) contar(r Resultado) {
	p.Concluidas++
	if r.falhou() {
		p.Erros++
	}
	if r.Codigo != 0 {
		p.respondidas++
		p.soma += r.Duracao
		p.Media = p.soma / time.Duration(p.respondidas)
	}
}

// PorcentoDeErros vai de 0 a 100.
func (p Parte) PorcentoDeErros() int { return 100 * p.Erros / max(1, p.Concluidas) }

// Respondidas são as que receberam algum código, mesmo que de erro.
func (r Resumo) Respondidas() int { return r.Concluidas - r.PorCodigo[0] }

// Erros são as que ficaram sem resposta ou receberam um código 4xx ou 5xx.
func (r Resumo) Erros() int {
	erros := r.PorCodigo[0]
	for codigo, n := range r.PorCodigo {
		if codigo >= 400 {
			erros += n
		}
	}
	return erros
}

// Iniciar cria o CSV na pasta e começa a disparar, sem esperar o fim.
func Iniciar(p Plano, pasta string) (*Teste, error) {
	if err := p.Validar(); err != nil {
		return nil, err
	}
	agora := time.Now()
	csv, err := criarArquivo(pasta, p.nome(), agora)
	if err != nil {
		return nil, err
	}
	ctx, parar := context.WithCancel(context.Background())
	t := &Teste{plano: p, csv: csv, parar: parar, inicio: agora, fim: make(chan struct{})}
	t.resumo = Resumo{Total: p.Total(), PorSegundo: p.porRodada(), PorCodigo: map[int]int{}, Arquivo: csv.nome}

	for _, c := range p.Chamadas {
		t.resumo.Partes = append(t.resumo.Partes, Parte{Nome: c.Requisicao.Nome, Metodo: c.Requisicao.Metodo})
	}

	resultados := make(chan Resultado, simultaneas)
	go t.disparar(ctx, resultados)
	go t.anotar(resultados)
	return t, nil
}

// Parar cancela o que falta. O CSV fica com o que já foi feito.
func (t *Teste) Parar() {
	t.trava.Lock()
	if !t.resumo.Acabou {
		t.resumo.Parado = true
	}
	t.trava.Unlock()
	t.parar()
}

// Esperar só retorna quando o CSV está completo.
func (t *Teste) Esperar() { <-t.fim }

// Resumo devolve uma cópia da contagem.
func (t *Teste) Resumo() Resumo {
	t.trava.Lock()
	defer t.trava.Unlock()
	r := t.resumo
	r.PorCodigo, r.Partes = maps.Clone(r.PorCodigo), slices.Clone(r.Partes)
	if !r.Acabou {
		t.medir(&r)
	}
	return r
}

// disparar solta uma rodada por segundo, com todas as requisições juntas. Ela não
// espera a rodada anterior: se esperasse, uma API lenta diminuiria a própria carga.
func (t *Teste) disparar(ctx context.Context, resultados chan<- Resultado) {
	var emVoo sync.WaitGroup
	defer func() {
		emVoo.Wait()
		close(resultados)
	}()
	envio, cancelar := context.WithDeadline(ctx, t.inicio.Add(t.plano.Duracao))
	defer cancelar()

	cliente := novoCliente()
	defer cliente.CloseIdleConnections()
	vagas := make(chan struct{}, simultaneas)
	proxima := t.inicio
	numero, vez := 0, 0
	for range t.plano.rodadas() {
		// Um atraso grande não é compensado, porque juntaria rodadas acima do limite.
		if limite := time.Now().Add(-folga); proxima.Before(limite) {
			proxima = limite
		}
		if !dormir(envio, time.Until(proxima)) {
			return
		}
		t.procurarGargalo()
		// Uma de cada por vez, para todas começarem juntas.
		for range t.plano.PorSegundo {
			vez++
			for qual, chamada := range t.plano.Chamadas {
				select {
				case vagas <- struct{}{}:
				case <-envio.Done():
					t.procurarGargalo()
					return
				}
				numero++
				n, v := numero, vez
				emVoo.Add(1)
				go func() {
					defer emVoo.Done()
					r := chamar(ctx, cliente, chamada, v)
					r.Numero, r.Chamada = n, qual
					<-vagas
					resultados <- r
				}()
			}
		}
		proxima = proxima.Add(time.Second)
	}
	<-envio.Done() // o último segundo também conta no tempo pedido
}

// dormir devolve false se o contexto acabar antes.
func dormir(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	relogio := time.NewTimer(d)
	defer relogio.Stop()
	select {
	case <-relogio.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// anotar é a única goroutine que escreve no CSV.
func (t *Teste) anotar(resultados <-chan Resultado) {
	defer close(t.fim)
	defer t.parar()
	var erro error
	for r := range resultados {
		if erro == nil {
			erro = t.csv.escrever(r)
			if erro == nil && len(resultados) == 0 { // só grava quando a fila esvazia
				erro = t.csv.gravar()
			}
			if erro != nil {
				t.parar() // sem onde anotar, não adianta continuar
			}
		}
		t.contar(r)
	}
	if err := t.csv.gravar(); erro == nil {
		erro = err
	}
	if err := t.csv.f.Close(); erro == nil {
		erro = err
	}
	slices.Sort(t.tempos) // só esta goroutine mexe neles
	t.trava.Lock()
	defer t.trava.Unlock()
	t.resumo.P95, t.resumo.P99 = percentil(t.tempos, 95), percentil(t.tempos, 99)
	t.resumo.Decorrido, t.resumo.Erro, t.resumo.Acabou = time.Since(t.inicio), erro, true
}

func (t *Teste) contar(r Resultado) {
	t.trava.Lock()
	defer t.trava.Unlock()
	s := &t.resumo
	if r.Falha == interrompida {
		s.Interrompidas++
		return
	}
	s.Concluidas++
	s.PorCodigo[r.Codigo]++
	t.medidor.contar(r, int(time.Since(t.inicio)/time.Second), s.PorSegundo)
	s.Partes[r.Chamada].contar(r)
	if r.Codigo == 0 {
		s.SemRespostaJa++
		return
	}
	s.SemRespostaJa = 0
	t.soma += r.Duracao
	t.tempos = append(t.tempos, r.Duracao)
	s.Media = t.soma / time.Duration(s.Respondidas())
	s.Maxima = max(s.Maxima, r.Duracao)
}
