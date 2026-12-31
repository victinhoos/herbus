package menu

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/requisicao"
)

func comAnexos() modelo {
	m := comRequisicoes(nil, "A")
	m.largura, m.altura = 150, 30
	m.lerAnexos = func(arquivos map[string]string) ([]requisicao.Anexo, error) {
		var anexos []requisicao.Anexo
		for campo, caminho := range arquivos {
			if strings.Contains(caminho, "sumiu") {
				return nil, errors.New("Não achei esse arquivo.")
			}
			anexos = append(anexos, requisicao.Anexo{Campo: campo, Nome: "cv.pdf", Conteudo: make([]byte, 2<<20)})
		}
		return anexos, nil
	}
	m.listarArquivos = func(string) ([]requisicao.Item, error) { return []requisicao.Item{{Nome: "cv.pdf"}}, nil }
	m.listarPasta = func(string) ([]requisicao.Item, error) { return nil, nil }
	m.ehExemplo = func(requisicao.Requisicao) bool { return false }
	m.pastaInicial = "/docs"
	m.valores = valoresIniciais
	return m
}

func TestEscolherArquivoNoFormulario(t *testing.T) {
	m, _ := enviar(comAnexos(), enter, letras("e"))
	m.foco = campoArquivos
	m, _ = enviar(m, tea.KeyMsg{Type: tea.KeyCtrlO}, enter)
	if m.atual != telaFormulario || m.campos[campoArquivos].texto != "arquivo: /docs/cv.pdf" || requisicao.Metodos[m.metodo] != "POST" {
		t.Fatalf("tela %v, campo %q", m.atual, m.campos[campoArquivos].texto)
	}
	m, _ = enviar(m, tea.KeyMsg{Type: tea.KeyCtrlS}, enter)
	if m.lista[0].Arquivos["arquivo"] != "/docs/cv.pdf" || !strings.Contains(m.verDetalhes(temas[0]), "cv.pdf · 2 MB") {
		t.Errorf("requisição %+v\n%s", m.lista[0], m.verDetalhes(temas[0]))
	}
	if _, fala := m.reacao(); fala != "São 200 MB por segundo!" {
		t.Errorf("fala = %q", fala)
	}
}

func TestArrastarArquivo(t *testing.T) {
	arrastar := func(caminho string) tea.Msg {
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(caminho), Paste: true}
	}
	m, _ := enviar(comAnexos(), enter, letras("e"))
	m.foco = campoArquivos
	m, _ = enviar(m, letras("foto:"), arrastar("'/a/1.png' "), arrastar("'/a/2.png' "))
	if texto := m.campos[campoArquivos].texto; texto != "foto: '/a/2.png'" {
		t.Errorf("arrastar de novo deveria trocar: %q", texto)
	}
	m, _ = enviar(m, letras(" |"), arrastar("/a/3.png"))
	if texto := m.campos[campoArquivos].texto; texto != "foto: '/a/2.png' | arquivo: /a/3.png" {
		t.Errorf("depois de | deveria juntar: %q", texto)
	}
	// Um PDF solto na tela Importar abre o formulário já com ele.
	m, _ = enviar(comAnexos(), letras("i"), arrastar("/a/cv.pdf"), enter)
	if m.atual != telaFormulario || m.campos[campoNome].texto != "A" || m.campos[campoArquivos].texto != "arquivo: /a/cv.pdf" {
		t.Errorf("tela %v, arquivo %q, aviso %q", m.atual, m.campos[campoArquivos].texto, m.aviso)
	}
}

func TestArquivoQueSumiu(t *testing.T) {
	m := comAnexos()
	m.lista[0].Metodo, m.lista[0].Arquivos = "POST", map[string]string{"a": "/sumiu.pdf"}
	m, _ = enviar(m, enter)
	m.noTeste = botaoIniciar
	if m, _ = enviar(m, enter); m.atual != telaDetalhes || m.aviso != "Não achei esse arquivo." {
		t.Errorf("tela %v, aviso %q", m.atual, m.aviso)
	}
}
