package requisicao

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

func ehCSV(arquivo string) bool {
	return strings.EqualFold(filepath.Ext(arquivo), ".csv")
}

// ehNumero é o que o JSON aceita como número: 007 e 1,5 ficam de fora.
var ehNumero = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// lerCSV usa a primeira linha como o nome das tags. Uma lista só de e-mails, sem essa
// linha, também serve e vira @email.
//
// Os valores são textos, para um CPF não perder o zero da frente. Para enviar um número,
// o título da coluna termina com :numero, como em "idade:numero".
func lerCSV(conteudo []byte) (Dados, error) {
	conteudo = semMarca(conteudo)
	if bytes.IndexByte(conteudo, 0) >= 0 {
		return nil, errors.New("Isso não é um CSV válido.")
	}
	if !utf8.Valid(conteudo) { // o Excel antigo salva em Latin-1, um byte por letra
		letras := make([]rune, len(conteudo))
		for i, b := range conteudo {
			letras[i] = rune(b)
		}
		conteudo = []byte(string(letras))
	}
	leitor := csv.NewReader(bytes.NewReader(conteudo))
	leitor.Comma = separadorDoCSV(conteudo)
	leitor.FieldsPerRecord = -1 // linhas mais curtas são completadas
	leitor.TrimLeadingSpace = true
	linhas, err := leitor.ReadAll()
	if err != nil {
		return nil, errors.New("Isso não é um CSV válido.")
	}
	if len(linhas) == 0 {
		return nil, errors.New("Esse CSV está vazio.")
	}

	titulos := linhas[0]
	primeira := 2 // número da primeira linha de dados, para os erros
	if slices.ContainsFunc(titulos, func(t string) bool { return strings.Contains(t, "@") }) {
		titulos, primeira = titulosDosValores(titulos), 1
	} else if linhas = linhas[1:]; len(linhas) == 0 {
		return nil, errors.New("O CSV só tem os títulos.")
	}

	dados := make(Dados, len(linhas))
	for i, linha := range linhas {
		dados[i] = Linha{}
		for coluna, titulo := range titulos {
			titulo, numero := strings.CutSuffix(strings.TrimSpace(titulo), ":numero")
			if titulo == "" {
				continue
			}
			var valor string
			if coluna < len(linha) {
				valor = strings.TrimSpace(linha[coluna])
			}
			texto, _ := json.Marshal(valor) // um texto sempre dá certo
			if numero {
				switch {
				case valor == "":
					texto = []byte("null")
				case ehNumero.MatchString(valor):
					texto = []byte(valor)
				default:
					return nil, fmt.Errorf("Linha %d: não é número.", i+primeira)
				}
			}
			dados[i][nomeDeTag(titulo)] = texto
		}
	}
	return dados, nil
}

// separadorDoCSV olha a primeira linha. O Excel em português usa ponto e vírgula.
func separadorDoCSV(conteudo []byte) rune {
	primeira, _, _ := bytes.Cut(conteudo, []byte("\n"))
	melhor, vezes := ',', bytes.Count(primeira, []byte(","))
	for _, s := range []rune{';', '\t'} {
		if n := bytes.Count(primeira, []byte(string(s))); n > vezes {
			melhor, vezes = s, n
		}
	}
	return melhor
}

// titulosDosValores inventa os títulos de um arquivo que já começa pelos valores.
func titulosDosValores(valores []string) []string {
	titulos := make([]string, len(valores))
	temEmail := false
	for i, v := range valores {
		titulos[i] = fmt.Sprintf("coluna%d", i+1)
		if strings.Contains(v, "@") && !temEmail {
			titulos[i], temEmail = "email", true
		}
	}
	return titulos
}
