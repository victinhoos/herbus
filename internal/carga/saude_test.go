package carga

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSaude(t *testing.T) {
	const ms = time.Millisecond
	bem := map[int]int{200: 1000}
	casos := []struct {
		nome string
		quer Saude
		r    Resumo
	}{
		{"nada ainda", Comecando, Resumo{}},
		{"primeiras respostas", Comecando, Resumo{Concluidas: 9, PorCodigo: map[int]int{200: 9}, Recente: Janela{9, 0, ms}}},
		{"sem problemas", Bem, Resumo{Concluidas: 1000, PorCodigo: bem, Decorrido: tempoParaBem, Recente: Janela{300, 0, ms}}},
		{"poucos erros", ComErros, Resumo{Concluidas: 1000, PorCodigo: bem, Recente: Janela{300, 9, ms}}},
		{"um erro em um teste pequeno", ComErros, Resumo{Concluidas: 3, PorCodigo: map[int]int{200: 2, 500: 1}, Recente: Janela{3, 1, ms}}},
		{"erros agora, depois de um bom começo", MuitosErros, Resumo{Concluidas: 1000, PorCodigo: bem, Recente: Janela{300, 40, ms}}},
		{"lenta desde o começo", Lenta, Resumo{Concluidas: 1000, PorCodigo: bem, MediaInicial: time.Second, Recente: Janela{300, 0, time.Second}}},
		{"ficou lenta", Piorou, Resumo{Concluidas: 1000, PorCodigo: bem, MediaInicial: 50 * ms, Recente: Janela{300, 0, 300 * ms}}},
		{"diferença que não se nota", Bem, Resumo{Concluidas: 1000, PorCodigo: bem, Decorrido: tempoParaBem, MediaInicial: ms, Recente: Janela{300, 0, 20 * ms}}},
		{"fila crescendo", Gargalo, Resumo{Concluidas: 1000, PorCodigo: bem, PorSegundo: 100, Atrasadas: 101}},
		{"travou sem responder nada", Gargalo, Resumo{PorSegundo: 100, Atrasadas: 200}},
		{"uma rodada de atraso é só lentidão", Comecando, Resumo{Concluidas: 1000, PorCodigo: bem, PorSegundo: 100, Atrasadas: 100}},
		{"caiu", Caiu, Resumo{Concluidas: 1005, PorCodigo: map[int]int{200: 1000, 0: 5}, SemRespostaJa: 5}},
		{"nunca respondeu", Muda, Resumo{Concluidas: 9, PorCodigo: map[int]int{0: 9}, SemRespostaJa: 9}},
		{"fim sem problemas", Bem, Resumo{Acabou: true, Concluidas: 9, PorCodigo: map[int]int{200: 9}}},
		{"fim com gargalo", Gargalo, Resumo{Acabou: true, Concluidas: 1000, PorCodigo: bem, GargaloEm: 4 * time.Second}},
		{"fim com muitos erros", MuitosErros, Resumo{Acabou: true, Concluidas: 9, PorCodigo: map[int]int{200: 5, 404: 4}}},
	}
	for _, c := range casos {
		if s := c.r.Saude(); s != c.quer {
			t.Errorf("%s: %d, quer %d", c.nome, s, c.quer)
		}
	}
}

// A janela esquece o que passou, mesmo quando os baldes são reaproveitados.
func TestJanelaSoTemOsUltimosSegundos(t *testing.T) {
	var m medidor
	for segundo := range 10 {
		m.contar(Resultado{Numero: segundo + 1, Codigo: 200, Duracao: time.Duration(segundo) * time.Second}, segundo, 1)
	}
	if j := m.janela(9); j.Concluidas != 3 || j.Media != 8*time.Second {
		t.Errorf("no segundo 9: %+v, quer as dos segundos 7, 8 e 9", j)
	}
	if j := m.janela(20); j.Concluidas != 0 {
		t.Errorf("bem depois: %+v, quer vazia", j)
	}
	if m.iniciais != 2 || m.somaInicial != time.Second {
		t.Errorf("começo: %d em %v", m.iniciais, m.somaInicial)
	}
}

// Com todas as vagas presas, as que não conseguiram sair também contam na fila.
func TestContaAsQueNaoSairam(t *testing.T) {
	teste := &Teste{inicio: time.Now().Add(-2500 * time.Millisecond)}
	teste.resumo = Resumo{Total: 50_000, PorSegundo: 5000, Concluidas: 3000}
	teste.procurarGargalo()
	if r := teste.Resumo(); r.Atrasadas != 7000 || r.GargaloEm == 0 || r.Saude() != Gargalo {
		t.Errorf("resumo = %+v", r)
	}
}

// Uma API que só atende uma por vez não acompanha a carga, e a fila cresce.
func TestAchaOGargalo(t *testing.T) {
	t.Parallel()
	vez := make(chan struct{}, 1)
	api := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case vez <- struct{}{}:
		case <-r.Context().Done(): // o teste parou
			return
		}
		time.Sleep(100 * time.Millisecond) // 10 por segundo
		<-vez
	}))
	defer api.Close()
	p := plano(api.URL, 30, 4*time.Second)
	p.Chamadas[0].Requisicao.Metodo = "GET" // assim o servidor percebe quando a conexão cai
	teste, err := Iniciar(p, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(3500 * time.Millisecond)
	if r := teste.Resumo(); r.Saude() != Gargalo || r.GargaloEm < time.Second {
		t.Errorf("saúde %d, %d atrasadas, gargalo em %v", r.Saude(), r.Atrasadas, r.GargaloEm)
	}
	teste.Parar()
	teste.Esperar()
}
