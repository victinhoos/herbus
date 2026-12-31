package menu

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"herbus/internal/carga"
	"herbus/internal/config"
	"herbus/internal/requisicao"
)

// Alguém apertando qualquer coisa, em qualquer tela e tamanho de janela, não pode
// derrubar o programa nem fazer o desenho passar da janela.
func TestTeclasAoAcaso(t *testing.T) {
	especiais := []tea.KeyType{tea.KeyEnter, tea.KeyEnter, tea.KeyEnter, tea.KeyDown, tea.KeyDown, tea.KeyUp, tea.KeyLeft, tea.KeyRight, tea.KeyRight,
		tea.KeyEsc, tea.KeyTab, tea.KeyShiftTab, tea.KeyBackspace, tea.KeyDelete, tea.KeyHome, tea.KeyEnd, tea.KeySpace, tea.KeyCtrlS, tea.KeyCtrlT, tea.KeyCtrlO}
	textos := []string{"e", "i", "t", "x", "g", "q", "h", "j", "k", "l", "A", "é", "1", "9", "0", "|", ":", "@", "{", "/a/cv.pdf", "http://localhost/@email", "{\"a\": 1}"}
	janelas := []tea.WindowSizeMsg{{Width: 164, Height: 26}, {Width: 80, Height: 24}, {Width: 120, Height: 16}, {Width: 42, Height: 14}}

	for semente := range uint64(12) {
		t.Run(fmt.Sprint(semente), func(t *testing.T) {
			t.Parallel()
			sorte := rand.New(rand.NewPCG(semente, 7))
			falhar := func(texto string) error {
				if sorte.IntN(5) == 0 {
					return errors.New(texto)
				}
				return nil
			}
			m := modelo{cfg: config.Config{Tema: "Ouro", FonteGrande: semente%2 == 0}, salvar: func(config.Config) error { return nil }}
			m.valores, m.pastaInicial = valoresIniciais, "/"
			m.lista = []requisicao.Requisicao{{Nome: "A", Metodo: "GET", URL: "http://localhost/"}, {Nome: "B", Metodo: "POST", URL: "http://exemplo.com/", Arquivos: map[string]string{"a": "/a.pdf"}, Dados: "/a.csv"}}
			m.salvarLista = func([]requisicao.Requisicao) error { return falhar("disco cheio") }
			m.ehExemplo = func(r requisicao.Requisicao) bool { return r.Nome == "A" }
			m.lerDados = func(string) (requisicao.Dados, error) {
				return requisicao.Dados{{"email": []byte(`"a"`)}}, falhar("Não achei esse arquivo.")
			}
			m.lerLista = func(string) ([]requisicao.Requisicao, error) {
				return []requisicao.Requisicao{{Nome: fmt.Sprint("N", sorte.IntN(9)), Metodo: "GET", URL: "http://localhost/"}}, falhar("Isso não é um JSON válido.")
			}
			m.lerAnexos = func(map[string]string) ([]requisicao.Anexo, error) {
				return []requisicao.Anexo{{Nome: "a.pdf", Conteudo: make([]byte, 99)}}, falhar("Não achei esse arquivo.")
			}
			m.listarPasta = func(string) ([]requisicao.Item, error) {
				return []requisicao.Item{{Nome: "p", Pasta: true}, {Nome: "a.json"}}, falhar("não abre")
			}
			m.listarArquivos = m.listarPasta
			m.listarTestes = func() ([]carga.Registro, error) {
				return make([]carga.Registro, sorte.IntN(9)), nil
			}
			m.lerTeste = func(string) (carga.Analise, error) {
				return carga.Analise{Concluidas: 1, Segundos: make([]carga.Segundo, sorte.IntN(3)), Faixas: make([]int, sorte.IntN(3))}, falhar("Esse teste está vazio.")
			}
			m.iniciar = func(p carga.Plano) (Teste, error) {
				return &testeFalso{resumo: carga.Resumo{Total: p.Total(), Concluidas: sorte.IntN(9), Acabou: sorte.IntN(2) == 0}}, falhar("sem disco")
			}

			var ultimas []string
			var janela tea.WindowSizeMsg
			visitadas := map[tela]bool{}
			for i := range 1500 {
				var msg tea.Msg = quadroMsg{}
				switch sorte.IntN(3) {
				case 0:
					msg = tea.KeyMsg{Type: especiais[sorte.IntN(len(especiais))], Alt: sorte.IntN(9) == 0}
				case 1:
					texto := textos[sorte.IntN(len(textos))]
					msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(texto), Paste: len(texto) > 1}
				}
				if i%200 == 0 {
					janela = janelas[sorte.IntN(len(janelas))]
					msg = janela
				}
				ultimas = append(ultimas, fmt.Sprintf("%v em %d", msg, m.atual))
				ultimas = ultimas[max(0, len(ultimas)-12):]
				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Fatalf("semente %d: %v\núltimas teclas: %q", semente, r, ultimas)
						}
					}()
					novo, cmd := m.Update(msg)
					m = novo.(modelo)
					if _, tecla := msg.(tea.KeyMsg); tecla && cmd != nil && m.atual == telaAnalise {
						novo, _ = m.Update(cmd())
						m = novo.(modelo)
					}
					visitadas[m.atual] = true
					m.quadro += sorte.IntN(3)
					if i%8 != 0 { // desenhar é a parte lenta
						return
					}
					if w, h := lipgloss.Size(m.View()); w > janela.Width || h > janela.Height {
						t.Fatalf("semente %d: %dx%d não cabe em %v\núltimas teclas: %q\n%s", semente, w, h, janela, ultimas, m.View())
					}
				}()
			}
			if len(visitadas) < 6 {
				t.Errorf("semente %d: só passou por %d telas", semente, len(visitadas))
			}
		})
	}
}
