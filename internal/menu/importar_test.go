package menu

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/requisicao"
)

func comArquivos(t *testing.T) (modelo, *testeFalso) {
	m, falso, _ := nosDetalhes("http://localhost")
	m.lerDados = func(arquivo string) (requisicao.Dados, error) {
		if arquivo != "/usuarios.json" && arquivo != "/casa/Downloads/usuarios.json" {
			return nil, errors.New("Não achei esse arquivo.")
		}
		return requisicao.Dados{{"cpf": json.RawMessage(`"1"`), "nome": json.RawMessage(`"Zé"`)}}, nil
	}
	m.lerLista = func(arquivo string) ([]requisicao.Requisicao, error) {
		if arquivo != "/lista.json" {
			return nil, nil
		}
		return []requisicao.Requisicao{{Nome: "A", Metodo: "GET", URL: "http://b"}, {Nome: "B", Metodo: "GET", URL: "http://b"}}, nil
	}
	m.ehExemplo = func(r requisicao.Requisicao) bool { return r.Nome == "Exemplo" }
	m.pastaInicial = "/casa"
	m.listarPasta = func(pasta string) ([]requisicao.Item, error) {
		pastas := map[string][]requisicao.Item{
			"/casa":           {{Nome: "Downloads", Pasta: true}, {Nome: "Quadros", Pasta: true}},
			"/casa/Downloads": {{Nome: "outro.json"}, {Nome: "usuarios.json"}},
			"/":               {{Nome: "casa", Pasta: true}, {Nome: "usuarios.json"}},
		}
		if itens, existe := pastas[pasta]; existe {
			return itens, nil
		}
		return nil, errors.New("sem permissão")
	}
	m, _ = enviar(m, tea.WindowSizeMsg{Width: 150, Height: 26})
	return m, falso
}

func TestImportar(t *testing.T) {
	m, _ := comArquivos(t)
	m, _ = enviar(m, letras("i"), letras("/quit.json"), enter) // q, i e t são texto aqui
	if m.atual != telaImportar || m.aviso == "" || m.lista[0].Dados != "" {
		t.Fatalf("arquivo que não existe: tela %v, aviso %q, dados %q", m.atual, m.aviso, m.lista[0].Dados)
	}
	m.busca = novoCampo("")
	m, _ = enviar(m, letras("/usuarios.json"), enter)
	if m.atual != telaDetalhes || m.lista[0].Dados != "/usuarios.json" || m.lista[0].URL != "http://localhost?cpf=@cpf&nome=@nome" {
		t.Fatalf("tela %v, aviso %q, %+v", m.atual, m.aviso, m.lista[0])
	}
	m, _ = enviar(m, letras("t"))
	if tela := m.verTags(temas[0]); !strings.Contains(tela, "@cpf") || strings.Count(tela, "@nome") != 1 {
		t.Errorf("tags:\n%s", tela)
	}
	m, _ = enviar(m, enter)
	if tela := m.verDetalhes(temas[0]); m.atual != telaDetalhes || !strings.Contains(tela, "usuarios.json · 1 linha") {
		t.Errorf("tela %v:\n%s", m.atual, tela)
	}
	// Editar a requisição não pode soltar o arquivo.
	m, _ = enviar(m, letras("e"), letras("2"), tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.lista[0].Nome != "A2" || m.lista[0].Dados != "/usuarios.json" {
		t.Errorf("depois de editar: %+v", m.lista[0])
	}
	// A pasta aberta é a do arquivo, e o item para tirar vem depois do de subir.
	m, _ = enviar(m, letras("i"))
	if m.pasta != "/" || !strings.Contains(m.verImportar(temas[0]), "Tirar usuarios.json") {
		t.Fatalf("pasta %q:\n%s", m.pasta, m.verImportar(temas[0]))
	}
	if m, _ = enviar(m, cima, enter); m.atual != telaDetalhes || m.lista[0].Dados != "" || m.dados != nil {
		t.Errorf("tela %v, dados %q", m.atual, m.lista[0].Dados)
	}
}

func TestArquivoQueSumiuNaoInicia(t *testing.T) {
	m, _ := comArquivos(t)
	m.lista[0].Dados = "/sumiu.json"
	m.noTeste = botaoIniciar
	if m, _ = enviar(m, enter); m.atual != telaDetalhes || m.aviso == "" {
		t.Errorf("tela %v, aviso %q", m.atual, m.aviso)
	}
}

func TestImportarParaUmaNova(t *testing.T) {
	for _, linha := range []int{linhaCriar, linhaImportar, linhaSair} {
		m, _ := comArquivos(t)
		m.atual, m.linha = telaRequisicoes, linha
		m, _ = enviar(m, letras("i"), letras("/usuarios.json"), enter)
		if tela := m.verTags(temas[0]); m.atual != telaTags || !strings.Contains(tela, "@cpf") {
			t.Fatalf("tela %v:\n%s", m.atual, tela)
		}
		m, _ = enviar(m, enter, letras("Nova"), baixo, baixo, letras("http://localhost/"), tea.KeyMsg{Type: tea.KeyCtrlS})
		if len(m.lista) != 2 || m.lista[1].Dados != "/usuarios.json" || !strings.Contains(m.lista[1].URL, "cpf=@cpf") || m.lista[0].Dados != "" {
			t.Errorf("aviso %q, lista %+v", m.aviso, m.lista)
		}
		// A próxima nova não pode herdar o arquivo.
		m, _ = enviar(m, baixo, enter)
		if m.comDados != "" || m.dados != nil {
			t.Errorf("a nova veio com %q", m.comDados)
		}
	}
}

func TestNavegarNasPastas(t *testing.T) {
	m, _ := comArquivos(t)
	esquerda := tea.KeyMsg{Type: tea.KeyLeft}
	m, _ = enviar(m, letras("i"), baixo, enter) // Quadros não abre
	if m.pasta != "/casa" || m.aviso == "" {
		t.Errorf("pasta %q, aviso %q", m.pasta, m.aviso)
	}
	m, _ = enviar(m, cima, enter)
	if m.pasta != "/casa/Downloads" {
		t.Fatalf("pasta %q", m.pasta)
	}
	if m, _ := enviar(m, esquerda); m.pasta != "/casa" || !strings.Contains(m.verImportar(temas[0]), "> Downloads/") {
		t.Errorf("← deveria subir com o cursor de onde saiu:\n%s", m.verImportar(temas[0]))
	}
	if m, _ := enviar(m, letras("zzz"), baixo, enter); m.atual != telaImportar {
		t.Errorf("busca sem resultado foi para a tela %v", m.atual)
	}
	m, _ = enviar(m, letras("USU"), enter)
	if m.atual != telaDetalhes || m.lista[0].Dados != "/casa/Downloads/usuarios.json" {
		t.Errorf("tela %v, dados %q, aviso %q", m.atual, m.lista[0].Dados, m.aviso)
	}
}

func TestArrastarDeNovoSubstitui(t *testing.T) {
	colar := func(texto string) tea.Msg {
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(texto), Paste: true}
	}
	casos := []struct {
		nome   string
		partes []tea.Msg
		quer   string
	}{
		{"colado duas vezes", []tea.Msg{colar("'/a/um.json' "), colar("'/a/dois.json' ")}, "'/a/dois.json' "},
		{"o mesmo duas vezes", []tea.Msg{colar("/a/um.json"), colar("/a/um.json")}, "/a/um.json"},
		{"terminal que nao avisa", []tea.Msg{letras("/a/um.json"), letras("/a/dois.json")}, "/a/dois.json"},
		{"um caminho em pedacos", []tea.Msg{letras("/a/pasta"), letras("/um.json")}, "/a/pasta/um.json"},
		{"depois de uma busca", []tea.Msg{letras("usu"), colar("/a/um.json")}, "/a/um.json"},
		{"digitar continua", []tea.Msg{colar("/a/"), letras("u"), letras("m")}, "/a/um"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m, _ := comArquivos(t)
			m, _ = enviar(m, append([]tea.Msg{letras("i")}, c.partes...)...)
			if m.busca.texto != c.quer {
				t.Errorf("ficou %q, quer %q", m.busca.texto, c.quer)
			}
		})
	}
}

func TestImportarNaoMudaOExemplo(t *testing.T) {
	m, _ := comArquivos(t)
	m.lista[0].Nome = "Exemplo"
	antes := m.lista[0].URL
	m, _ = enviar(m, letras("i"), letras("/usuarios.json"), enter, enter,
		letras("Minha"), baixo, baixo, letras("http://localhost/"), tea.KeyMsg{Type: tea.KeyCtrlS})
	if len(m.lista) != 2 || m.lista[0].URL != antes || m.lista[0].Dados != "" || m.lista[1].Dados == "" {
		t.Errorf("tela %v, aviso %q, lista %+v", m.atual, m.aviso, m.lista)
	}
}

func TestAtalhosComCapsLock(t *testing.T) {
	m, _ := comArquivos(t)
	if m, _ := enviar(m, letras("I")); m.atual != telaImportar {
		t.Errorf("I nos detalhes: tela %v", m.atual)
	}
	if m, _ := enviar(m, letras("T")); m.atual != telaTags {
		t.Errorf("T nos detalhes: tela %v", m.atual)
	}
	// No formulário, a maiúscula é texto.
	if m, _ := enviar(m, letras("E"), letras("I")); m.campos[campoNome].texto != "AI" {
		t.Errorf("nome = %q", m.campos[campoNome].texto)
	}
}

func TestOpcaoImportar(t *testing.T) {
	m := comRequisicoes(nil, "A")
	com, _ := comArquivos(t)
	m.importacao = com.importacao
	m, _ = enviar(m, baixo, baixo, enter)
	if m.atual != telaImportar || !m.criando() {
		t.Fatalf("tela %v, criando %v", m.atual, m.criando())
	}
	if m, _ = enviar(m, tea.KeyMsg{Type: tea.KeyEsc}); m.atual != telaRequisicoes || m.linha != linhaImportar {
		t.Errorf("esc deveria voltar para a opção; tela %v, linha %d", m.atual, m.linha)
	}
}

func TestImportarRequisicoesProntas(t *testing.T) {
	m, _ := comArquivos(t)
	m, _ = enviar(m, letras("i"), letras("/lista.json"), enter)
	if m.atual != telaRequisicoes || len(m.lista) != 3 || m.escolhida != 1 || m.lista[1].Nome != "A 2" || m.lista[2].Nome != "B" || !m.importou {
		t.Fatalf("tela %v, aviso %q, escolhida %d, lista %+v", m.atual, m.aviso, m.escolhida, m.lista)
	}
	m, _ = enviar(m, letras("i"), letras("/lista.json"), enter)
	if m.atual != telaImportar || m.aviso == "" || len(m.lista) != 3 {
		t.Errorf("de novo: tela %v, aviso %q, %d na lista", m.atual, m.aviso, len(m.lista))
	}
}
