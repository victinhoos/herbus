// Package requisicao define as chamadas HTTP que o Herbus testa e as guarda em JSON.
package requisicao

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Metodos que podem ser escolhidos. O primeiro é o padrão.
var Metodos = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}

// Requisicao é uma chamada HTTP salva pelo usuário.
type Requisicao struct {
	Nome       string            `json:"nome"`
	Metodo     string            `json:"metodo"`
	URL        string            `json:"url"`
	Cabecalhos map[string]string `json:"cabecalhos,omitempty"`
	Corpo      json.RawMessage   `json:"corpo,omitempty"`    // JSON guardado como foi escrito
	Arquivos   map[string]string `json:"arquivos,omitempty"` // campo e caminho; com eles, o corpo vira um formulário
	Dados      string            `json:"dados,omitempty"`    // arquivo .csv ou .json com valores para as tags
}

// Validar explica o primeiro problema encontrado, em um texto que cabe na fala da
// personagem.
func (r Requisicao) Validar() error {
	if strings.TrimSpace(r.Nome) == "" {
		return errors.New("Falta dar um nome.")
	}
	if !slices.Contains(Metodos, r.Metodo) {
		return fmt.Errorf("Não conheço o método %q.", r.Metodo)
	}
	u, err := url.Parse(r.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("A URL começa com http://")
	}
	if len(r.Corpo) > 0 && !json.Valid(r.Corpo) {
		return errors.New("O corpo não é um JSON válido.")
	}
	return r.validarArquivos()
}

// separador fica entre os cabeçalhos quando eles são escritos em uma linha só.
// Vírgula e ponto e vírgula não servem, porque aparecem dentro dos valores.
const separador = "|"

// LerCabecalhos entende um texto como "Accept: text/html | X-Id: 1".
func LerCabecalhos(texto string) (map[string]string, error) {
	lidos := map[string]string{}
	for _, parte := range strings.Split(texto, separador) {
		if strings.TrimSpace(parte) == "" {
			continue
		}
		nome, valor, achou := strings.Cut(parte, ":")
		nome = strings.TrimSpace(nome)
		if !achou || nome == "" || strings.ContainsAny(nome, " \t") {
			return nil, errors.New("Cabeçalho é Nome: valor")
		}
		lidos[nome] = strings.TrimSpace(valor)
	}
	return lidos, nil
}

// EscreverCabecalhos faz o contrário de LerCabecalhos, em ordem alfabética.
func EscreverCabecalhos(cabecalhos map[string]string) string {
	var partes []string
	for nome, valor := range cabecalhos {
		partes = append(partes, nome+": "+valor)
	}
	slices.Sort(partes)
	return strings.Join(partes, " "+separador+" ")
}
