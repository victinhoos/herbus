package requisicao

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Dados são as linhas de um arquivo .csv ou .json do usuário. Cada campo vira uma tag, e cada
// requisição usa a linha seguinte, voltando à primeira no fim.
type Dados []Linha

// Linha guarda os valores como estão no arquivo, pelo nome da tag, sem o arroba.
type Linha map[string]json.RawMessage

const maximoDeDados = 50 << 20 // 50 MB

// nomeUnico é o campo de uma lista simples, como ["a@x.com", "b@x.com"].
const nomeUnico = "valor"

// LerDados lê um .csv ou um .json com uma lista de objetos ou de valores simples. Os
// erros têm textos que cabem na fala da personagem.
func LerDados(arquivo string) (Dados, error) {
	conteudo, err := lerArquivo(arquivo)
	if err != nil {
		return nil, err
	}
	if ehCSV(arquivo) {
		return lerCSV(conteudo)
	}
	return lerLinhas(conteudo)
}

func lerArquivo(arquivo string) ([]byte, error) { return lerArquivoAte(arquivo, maximoDeDados) }

func lerArquivoAte(arquivo string, maximo int64) ([]byte, error) {
	info, err := os.Stat(arquivo)
	switch {
	case err != nil:
		return nil, errors.New("Não achei esse arquivo.")
	case !info.Mode().IsRegular():
		return nil, errors.New("Isso não é um arquivo.")
	case info.Size() > maximo:
		return nil, fmt.Errorf("O arquivo passou de %d MB.", maximo>>20)
	}
	conteudo, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, errors.New("Não consegui abrir isso.")
	}
	return conteudo, nil
}

// semMarca tira os espaços das pontas e a marca que o Windows põe no começo.
func semMarca(conteudo []byte) []byte {
	return bytes.TrimSpace(bytes.TrimPrefix(conteudo, []byte("\ufeff")))
}

func lerLinhas(conteudo []byte) (Dados, error) {
	conteudo = semMarca(conteudo)
	if !json.Valid(conteudo) {
		return nil, errors.New("Isso não é um JSON válido.")
	}
	var itens []json.RawMessage
	if conteudo[0] == '{' { // um objeto sozinho é uma lista de um
		itens = []json.RawMessage{conteudo}
	} else if json.Unmarshal(conteudo, &itens) != nil {
		return nil, errors.New("O JSON deve ser uma lista.")
	}
	if len(itens) == 0 {
		return nil, errors.New("Essa lista está vazia.")
	}

	dados := make(Dados, len(itens))
	campos := map[string]bool{}
	for i, item := range itens {
		dados[i] = Linha{}
		if item[0] != '{' {
			dados[i][nomeUnico] = item
			campos[nomeUnico] = true
			continue
		}
		var objeto map[string]json.RawMessage
		if err := json.Unmarshal(item, &objeto); err != nil {
			return nil, errors.New("Isso não é um JSON válido.")
		}
		for nome, valor := range objeto {
			tag := nomeDeTag(nome)
			dados[i][tag] = valor
			campos[tag] = true
		}
	}
	// Um campo que falta em uma linha vira null, para a tag nunca ser enviada crua.
	for _, linha := range dados {
		for campo := range campos {
			if _, existe := linha[campo]; !existe {
				linha[campo] = json.RawMessage("null")
			}
		}
	}
	return dados, nil
}

var foraDaTag = regexp.MustCompile(`[^\p{L}\p{N}_]+`)

// nomeDeTag troca o que não pode estar em uma tag: "data de nascimento" vira
// "data_de_nascimento".
func nomeDeTag(campo string) string {
	nome := foraDaTag.ReplaceAllString(campo, "_")
	if nome == "" || '0' <= nome[0] && nome[0] <= '9' {
		nome = "_" + nome
	}
	return nome
}

// Campos lista os nomes das tags do arquivo, em ordem alfabética.
func (d Dados) Campos() []string {
	if len(d) == 0 {
		return nil
	}
	return slices.Sorted(maps.Keys(d[0]))
}

// CaminhoCompleto entende o que se cola ou arrasta para um terminal: com aspas, com
// ~, com barras antes dos espaços ou começando com file://.
func CaminhoCompleto(texto string) (string, error) {
	texto = strings.TrimSpace(texto)
	aspas := false
	for _, a := range []string{`'`, `"`} {
		if len(texto) >= 2 && strings.HasPrefix(texto, a) && strings.HasSuffix(texto, a) {
			texto, aspas = texto[1:len(texto)-1], true
		}
	}
	if resto, ok := strings.CutPrefix(texto, "file://"); ok {
		if limpo, err := url.PathUnescape(resto); err == nil {
			texto = limpo
		}
	} else if !aspas {
		texto = strings.ReplaceAll(texto, `\ `, " ")
	}
	if resto, ok := strings.CutPrefix(texto, "~/"); ok {
		pasta, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		texto = filepath.Join(pasta, resto)
	}
	return filepath.Abs(texto)
}
