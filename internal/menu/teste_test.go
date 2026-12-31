package menu

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/carga"
	"herbus/internal/personagem"
)

type testeFalso struct {
	resumo carga.Resumo
	parou  bool
}

func (t *testeFalso) Resumo() carga.Resumo { return t.resumo }
func (t *testeFalso) Parar()               { t.parou = true }
func (t *testeFalso) Esperar()             {}

// nosDetalhes abre a única requisição e guarda em pedido o teste iniciado.
func nosDetalhes(url string) (m modelo, falso *testeFalso, pedido *carga.Plano) {
	falso, pedido = &testeFalso{}, &carga.Plano{}
	m = comRequisicoes(nil, "A")
	m.lista[0].URL = url
	m.valores = valoresIniciais
	m.iniciar = func(p carga.Plano) (Teste, error) { *pedido = p; return falso, nil }
	m, _ = enviar(m, enter)
	return m, falso, pedido
}

func TestEscolherTamanhoETempo(t *testing.T) {
	m, _, pedido := nosDetalhes("http://localhost")
	m, _ = enviar(m, letras("2"), direita, baixo, direita, baixo, letras("3"), letras("0"), baixo, direita, baixo, enter)
	if m.atual != telaTeste || pedido.PorSegundo != 3 || pedido.Duracao != time.Hour+30*time.Minute+11*time.Second {
		t.Errorf("tela %v, pediu %d por segundo em %v (aviso %q)", m.atual, pedido.PorSegundo, pedido.Duracao, m.aviso)
	}
}

func TestMudarNumeros(t *testing.T) {
	apaga := tea.KeyMsg{Type: tea.KeyBackspace}
	esquerda := tea.KeyMsg{Type: tea.KeyLeft}
	casos := []struct {
		nome   string
		linha  int
		teclas []tea.Msg
		quer   int
	}{
		{"digitar troca o valor", linhaTamanho, []tea.Msg{letras("7"), letras("5")}, 75},
		{"seta sobe de um em um", linhaTamanho, []tea.Msg{letras("7"), letras("5"), direita}, 76},
		{"seta desce de um em um", linhaTamanho, []tea.Msg{letras("7"), letras("5"), esquerda}, 74},
		{"apagar um algarismo", linhaTamanho, []tea.Msg{apaga}, 10},
		{"minutos dao a volta", linhaMinutos, []tea.Msg{esquerda}, 59},
		{"minutos nao passam de 59", linhaMinutos, []tea.Msg{letras("6"), letras("1")}, 1},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m, _, _ := nosDetalhes("http://localhost")
			m.noTeste = c.linha
			if m, _ = enviar(m, c.teclas...); m.valores[c.linha] != c.quer {
				t.Errorf("valor = %d, quer %d", m.valores[c.linha], c.quer)
			}
		})
	}
}

func TestAPIDeForaPedeConfirmacao(t *testing.T) {
	m, _, _ := nosDetalhes("http://exemplo.com")
	m.noTeste = botaoIniciar
	if m, _ := enviar(m, enter); m.confirmando || m.aviso == "" {
		t.Error("100 por segundo passa do limite para uma API de fora")
	}
	m.valores[linhaTamanho] = 50
	m, _ = enviar(m, enter)
	if m.atual != telaDetalhes || !m.confirmando {
		t.Fatal("deveria pedir confirmação antes de disparar")
	}
	if m, _ := enviar(m, cima, baixo, enter); m.atual != telaDetalhes {
		t.Error("outra tecla deveria cancelar a confirmação")
	}
	if m, _ := enviar(m, enter); m.atual != telaTeste {
		t.Error("o segundo enter deveria iniciar")
	}
}

func TestReacaoAoTeste(t *testing.T) {
	certas := map[int]int{200: 100}
	casos := []struct {
		quer personagem.Humor
		r    carga.Resumo
	}{
		{personagem.Focada, carga.Resumo{}},
		{personagem.Feliz, carga.Resumo{Concluidas: 100, PorCodigo: certas, Decorrido: time.Minute}},
		{personagem.Feliz, carga.Resumo{Concluidas: 100, PorCodigo: certas, Acabou: true}},
		{personagem.Neutra, carga.Resumo{Concluidas: 100, PorCodigo: certas, Acabou: true, Parado: true}},
		{personagem.Preocupada, carga.Resumo{Concluidas: 100, PorCodigo: certas, Recente: carga.Janela{Concluidas: 100, Erros: 2}}},
		{personagem.Preocupada, carga.Resumo{Concluidas: 100, PorCodigo: certas, Recente: carga.Janela{Media: 2 * time.Second}}},
		{personagem.Preocupada, carga.Resumo{Concluidas: 100, PorCodigo: certas, MediaInicial: time.Millisecond, Recente: carga.Janela{Media: time.Second / 2}}},
		{personagem.Preocupada, carga.Resumo{Concluidas: 100, PorCodigo: certas, Acabou: true, GargaloEm: time.Second}},
		{personagem.Assustada, carga.Resumo{Concluidas: 100, PorCodigo: certas, PorSegundo: 10, Atrasadas: 30}},
		{personagem.Assustada, carga.Resumo{Concluidas: 9, PorCodigo: map[int]int{200: 5, 404: 4}, Acabou: true}},
		{personagem.Triste, carga.Resumo{Concluidas: 9, PorCodigo: map[int]int{0: 9}, SemRespostaJa: 9}},
		{personagem.Morta, carga.Resumo{Concluidas: 90, PorCodigo: map[int]int{200: 85, 0: 5}, SemRespostaJa: 5}},
	}
	for _, c := range casos {
		m := modelo{atual: telaTeste, quadro: quadrosSono + 1}
		m.visto = c.r
		if h, _ := m.reacao(); h != c.quer {
			t.Errorf("%+v: %v, quer %v", c.r, h, c.quer)
		}
	}
}

func TestPararEVoltar(t *testing.T) {
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	m, falso, _ := nosDetalhes("http://localhost")
	m.noTeste = botaoIniciar
	m, _ = enviar(m, enter, esc)
	if !falso.parou || m.atual != telaTeste {
		t.Fatalf("esc deveria parar e continuar mostrando; parou %v, tela %v", falso.parou, m.atual)
	}
	falso.resumo = carga.Resumo{Total: 9, Concluidas: 4, PorCodigo: map[int]int{404: 3, 200: 1}, Acabou: true, Parado: true, Arquivo: "resultados/a.csv"}
	m, _ = enviar(m, tea.WindowSizeMsg{Width: 150, Height: 26}, quadroMsg{})
	if tela := m.verTeste(temas[0]); !strings.Contains(tela, "404: 3 · 200: 1") || !strings.Contains(tela, "a.csv") {
		t.Errorf("resultado:\n%s", tela)
	}
	if m, _ = enviar(m, enter); m.atual != telaDetalhes {
		t.Errorf("enter deveria voltar, tela %v", m.atual)
	}
}

// Passar do recomendado é permitido, com um aviso que fica na tela.
func TestAvisaAcimaDoRecomendado(t *testing.T) {
	const aviso = "Mais de 1000 não é recomendado!"
	m, _, pedido := nosDetalhes("http://localhost")
	m, _ = enviar(m, letras("1"), letras("0"), letras("0"), letras("0"))
	if _, fala := m.reacao(); fala == aviso {
		t.Error("1000 ainda é recomendado")
	}
	if m, _ = enviar(m, direita, baixo); m.valores[linhaTamanho] != 1001 {
		t.Errorf("a seta foi para %d, quer 1001", m.valores[linhaTamanho])
	}
	if _, fala := m.reacao(); fala != aviso {
		t.Errorf("fala %q", fala)
	}
	m.valores[linhaTamanho], m.noTeste = 50_000, linhaTamanho
	m.noTeste = botaoIniciar
	if m, _ = enviar(m, enter); m.atual != telaTeste || pedido.PorSegundo != 50_000 {
		t.Errorf("deveria iniciar; tela %v, aviso %q", m.atual, m.aviso)
	}
}

func TestAvisaAcimaDoRecomendadoNaSoma(t *testing.T) {
	m, _ := tresRequisicoes()
	m, _ = enviar(m, altDireita, enter)
	m.valores[linhaTamanho] = 501
	if _, fala := m.reacao(); !strings.Contains(fala, "não é recomendado") {
		t.Errorf("fala %q", fala)
	}
}

func TestSegurarASetaAcelera(t *testing.T) {
	esquerda := tea.KeyMsg{Type: tea.KeyLeft}
	// apertar repete a tecla com uma pausa, em quadros, antes de cada uma.
	apertar := func(m modelo, tecla tea.Msg, vezes, pausa int) modelo {
		for range vezes {
			m.quadro += pausa
			m, _ = enviar(m, tecla)
		}
		return m
	}
	inicio, _, _ := nosDetalhes("http://localhost")
	if m := apertar(inicio, direita, 37, 4); m.valores[linhaTamanho] != 137 {
		t.Errorf("37 toques: %d, quer 137", m.valores[linhaTamanho])
	}
	m := apertar(inicio, direita, 100, 1)
	if v := m.valores[linhaTamanho]; v < 10_000 || v%1000 != 0 {
		t.Errorf("segurando: %d", v)
	}
	antes := m.valores[linhaTamanho]
	if m = apertar(m, direita, 1, 20); m.valores[linhaTamanho] != antes+1 {
		t.Errorf("depois de soltar, um toque foi de %d para %d", antes, m.valores[linhaTamanho])
	}
	visto100 := false
	m.quadro += 20
	for range 200 {
		m = apertar(m, esquerda, 1, 1)
		visto100 = visto100 || m.valores[linhaTamanho] == 100
	}
	if !visto100 || m.valores[linhaTamanho] != 1 {
		t.Errorf("descendo: passou pelo 100 = %v, parou em %d", visto100, m.valores[linhaTamanho])
	}
	m.valores[linhaTamanho] = carga.MaximoDeRequisicoes
	if m = apertar(m, direita, 1, 20); m.valores[linhaTamanho] != carga.MaximoDeRequisicoes {
		t.Errorf("passou do máximo: %d", m.valores[linhaTamanho])
	}
}
