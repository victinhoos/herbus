package requisicao

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
)

// noArquivo é uma requisição em um arquivo para importar. Ela é igual à salva, mais o
// "tags", que é o nome fácil de "dados".
type noArquivo struct {
	Requisicao
	Tags string `json:"tags"`
}

// LerRequisicoes lê as requisições prontas de um .json:
//
//	{"tags": "emails.csv", "requisicoes": [{"nome": "...", "metodo": "POST", "url": "..."}]}
//
// O "tags" é opcional e pode ficar dentro de uma requisição, valendo só para ela.
// Também serve uma lista só com as requisições. Se o arquivo for de dados para as tags,
// e não de requisições, a lista e o erro são nil.
func LerRequisicoes(arquivo string) ([]Requisicao, error) {
	if ehCSV(arquivo) {
		return nil, nil
	}
	conteudo, err := lerArquivo(arquivo)
	if err != nil {
		return nil, err
	}
	itens, tags, err := separarRequisicoes(conteudo)
	if itens == nil || err != nil {
		return nil, err
	}

	lista := make([]Requisicao, len(itens))
	conferidos := map[string]bool{}
	for i, item := range itens {
		var lida noArquivo
		if json.Unmarshal(item, &lida) != nil {
			return nil, fmt.Errorf("%dª: tem um campo errado.", i+1)
		}
		r := lida.Requisicao
		r.Nome = limparNome(r.Nome)
		r.Metodo = cmp.Or(strings.ToUpper(strings.TrimSpace(r.Metodo)), Metodos[0])
		r.URL = strings.TrimSpace(r.URL)
		if string(r.Corpo) == "null" {
			r.Corpo = nil
		}
		if err := r.Validar(); err != nil {
			return nil, fmt.Errorf("%dª: %w", i+1, err)
		}
		if r.Dados = cmp.Or(lida.Tags, r.Dados, tags); r.Dados != "" {
			if r.Dados, err = caminhoAoLado(arquivo, r.Dados); err != nil {
				return nil, err
			}
			if !conferidos[r.Dados] {
				if _, err := LerDados(r.Dados); err != nil {
					return nil, fmt.Errorf("Tags: %w", err)
				}
				conferidos[r.Dados] = true
			}
		}
		for campo, caminho := range r.Arquivos {
			if r.Arquivos[campo], err = caminhoAoLado(arquivo, caminho); err != nil {
				return nil, err
			}
		}
		if _, err := LerAnexos(r.Arquivos); err != nil {
			return nil, fmt.Errorf("%dª: %w", i+1, err)
		}
		lista[i] = r
	}
	return lista, nil
}

// separarRequisicoes devolve nil se o conteúdo não for de requisições. Uma lista só é
// de requisições se a primeira tiver url e metodo, porque dados também podem ter url.
func separarRequisicoes(conteudo []byte) (itens []json.RawMessage, tags string, err error) {
	conteudo = semMarca(conteudo)
	if !json.Valid(conteudo) {
		return nil, "", errors.New("Isso não é um JSON válido.")
	}
	var pacote struct {
		Tags        string          `json:"tags"`
		Requisicoes json.RawMessage `json:"requisicoes"`
	}
	erroNoPacote := json.Unmarshal(conteudo, &pacote)
	if pacote.Requisicoes != nil {
		if erroNoPacote != nil {
			return nil, "", errors.New("O tags é o nome do arquivo.")
		}
		if json.Unmarshal(pacote.Requisicoes, &itens) != nil {
			return nil, "", errors.New("requisicoes é uma lista.")
		}
		if len(itens) == 0 {
			return nil, "", errors.New("Essa lista está vazia.")
		}
		return itens, pacote.Tags, nil
	}
	if conteudo[0] == '{' {
		itens = []json.RawMessage{conteudo}
	} else if json.Unmarshal(conteudo, &itens) != nil {
		return nil, "", nil
	}
	var campos map[string]json.RawMessage
	if len(itens) == 0 || json.Unmarshal(itens[0], &campos) != nil || campos["url"] == nil || campos["metodo"] == nil {
		return nil, "", nil
	}
	return itens, "", nil
}

// caminhoAoLado procura o arquivo na pasta de quem o citou, para os dois poderem mudar
// de lugar juntos.
func caminhoAoLado(quemCita, texto string) (string, error) {
	texto = strings.TrimSpace(texto)
	if !filepath.IsAbs(texto) && !strings.HasPrefix(texto, "~/") {
		return filepath.Join(filepath.Dir(quemCita), texto), nil
	}
	return CaminhoCompleto(texto)
}

// limparNome deixa em uma linha, sem códigos que mexeriam no terminal.
func limparNome(nome string) string {
	nome = strings.Join(strings.Fields(nome), " ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, nome)
}

// Juntar põe as novas no fim da lista e diz quantas entraram. Uma idêntica a outra que
// já existe fica de fora, e um nome repetido ganha um número: nada é substituído.
func Juntar(lista, novas []Requisicao) ([]Requisicao, int) {
	juntas := append([]Requisicao(nil), lista...)
	for _, nova := range novas {
		nome := nova.Nome
		repetida := false
		for n := 2; ; n++ {
			igual := posicao(juntas, nova.Nome)
			if igual < 0 {
				break
			}
			if repetida = mesma(juntas[igual], nova); repetida {
				break
			}
			nova.Nome = fmt.Sprintf("%s %d", nome, n)
		}
		if !repetida {
			juntas = append(juntas, nova)
		}
	}
	return juntas, len(juntas) - len(lista)
}

func posicao(lista []Requisicao, nome string) int {
	for i, r := range lista {
		if r.Nome == nome {
			return i
		}
	}
	return -1
}

// mesma compara pelo JSON, que ignora os espaços do corpo.
func mesma(a, b Requisicao) bool {
	textoA, erroA := json.Marshal(a)
	textoB, erroB := json.Marshal(b)
	return erroA == nil && erroB == nil && bytes.Equal(textoA, textoB)
}
