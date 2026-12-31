package menu

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"herbus/internal/requisicao"
)

// anexacao é o estado dos arquivos enviados junto com as requisições.
type anexacao struct {
	lerAnexos      func(arquivos map[string]string) ([]requisicao.Anexo, error)
	listarArquivos func(pasta string) ([]requisicao.Item, error)

	anexando   bool                 // telaImportar está escolhendo um anexo
	anexos     [][]requisicao.Anexo // de cada um dos alvos do teste
	erroAnexos error
}

// abrirAnexar usa a busca do Importar, mas mostra todos os arquivos.
func (m modelo) abrirAnexar() modelo {
	m.atual, m.aviso, m.anexando = telaImportar, "", true
	return m.abrirPrimeiraPasta()
}

// ehAnexo diz se o arquivo só serve para ser enviado, como um PDF.
func ehAnexo(texto string) bool {
	caminho, err := requisicao.CaminhoCompleto(texto)
	extensao := strings.ToLower(filepath.Ext(caminho))
	return texto != "" && err == nil && extensao != "" && extensao != ".json" && extensao != ".csv"
}

// anexar põe o arquivo no formulário. Vindo do Importar, abre o da requisição.
func (m modelo) anexar(texto string) modelo {
	caminho, err := requisicao.CaminhoCompleto(texto)
	if err == nil {
		_, err = m.lerAnexos(map[string]string{"arquivo": caminho})
	}
	if err != nil {
		m.aviso = err.Error()
		return m
	}
	if !m.anexando {
		r := requisicao.Requisicao{Metodo: "POST"}
		if !m.criando() {
			r = m.lista[m.escolhida]
		}
		m = m.abrirFormulario(r)
	}
	m.atual, m.anexando = telaFormulario, false
	return m.porArquivo(caminho)
}

// porArquivo troca o último arquivo do campo, mantendo o nome que o usuário deu. Depois
// de um |, acrescenta outro.
func (m modelo) porArquivo(caminho string) modelo {
	antes := m.campos[campoArquivos].texto
	inicio := strings.LastIndex(antes, "|") + 1
	nome, _, temNome := strings.Cut(antes[inicio:], ":")
	if nome = strings.TrimSpace(nome); !temNome || nome == "" || requisicao.ComecaComoCaminho(antes[inicio:]) {
		nome = "arquivo"
	}
	novo := nome + ": " + strings.TrimSpace(caminho)
	if inicio > 0 {
		novo = antes[:inicio] + " " + novo
	}
	m.campos[campoArquivos] = novoCampo(novo)
	if !requisicao.AceitaArquivos(requisicao.Metodos[m.metodo]) {
		m.metodo = slices.Index(requisicao.Metodos, "POST")
	}
	return m
}

// teclaNosArquivos troca o caminho quando outro é arrastado, em vez de juntar os dois.
func (m modelo) teclaNosArquivos(msg tea.KeyMsg) modelo {
	texto := string(msg.Runes)
	vazio := strings.TrimSpace(m.campos[campoArquivos].texto) == ""
	if len(msg.Runes) > 1 && (msg.Paste || vazio) && requisicao.ComecaComoCaminho(texto) {
		return m.porArquivo(texto)
	}
	m.campos[campoArquivos] = m.campos[campoArquivos].tecla(msg)
	return m
}

// carregarAnexos lê os arquivos de tudo o que será testado.
func (m modelo) carregarAnexos() modelo {
	m.anexos, m.erroAnexos = nil, nil
	for _, r := range m.alvos() {
		var anexos []requisicao.Anexo
		if len(r.Arquivos) > 0 {
			var err error
			if anexos, err = m.lerAnexos(r.Arquivos); err != nil {
				m.anexos, m.erroAnexos = nil, err
				return m
			}
		}
		m.anexos = append(m.anexos, anexos)
	}
	return m
}

// resumoDosAnexos aparece nos detalhes: "curriculo.pdf · 2 MB".
func (m modelo) resumoDosAnexos() string {
	if len(m.anexos) == 0 || len(m.anexos[0]) == 0 {
		return ""
	}
	var total int64
	for _, a := range m.anexos[0] {
		total += int64(len(a.Conteudo))
	}
	if n := len(m.anexos[0]); n > 1 {
		return fmt.Sprintf("%d arquivos · %s", n, emBytes(total))
	}
	return m.anexos[0][0].Nome + " · " + emBytes(total)
}

// emBytes escreve um tamanho como 340 KB ou 2,5 MB.
func emBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return comVirgula(float64(n)/(1<<30)) + " GB"
	case n >= 1<<20:
		return comVirgula(float64(n)/(1<<20)) + " MB"
	case n >= 1<<10:
		return fmt.Sprint(n>>10) + " KB"
	}
	return fmt.Sprint(n) + " bytes"
}
