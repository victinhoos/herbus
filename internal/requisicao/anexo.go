package requisicao

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"mime"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const maximoDoAnexo = 20 << 20 // 20 MB

// campoPadrao é o nome do campo quando o usuário só diz o arquivo.
const campoPadrao = "arquivo"

// Anexo é um arquivo enviado junto, como um PDF ou uma foto, já na memória.
type Anexo struct {
	Campo    string // o nome que a API espera
	Nome     string
	Tipo     string
	Conteudo []byte
}

// LerAnexos lê os arquivos de uma requisição, em ordem alfabética dos campos.
func LerAnexos(arquivos map[string]string) ([]Anexo, error) {
	var anexos []Anexo
	for _, campo := range slices.Sorted(maps.Keys(arquivos)) {
		conteudo, err := lerArquivoAte(arquivos[campo], maximoDoAnexo)
		if err != nil {
			return nil, err
		}
		tipo := cmp.Or(mime.TypeByExtension(filepath.Ext(arquivos[campo])), http.DetectContentType(conteudo))
		anexos = append(anexos, Anexo{campo, filepath.Base(arquivos[campo]), tipo, conteudo})
	}
	return anexos, nil
}

// letraDeDisco é o começo de um caminho do Windows, e não o nome de um campo.
var letraDeDisco = regexp.MustCompile(`^[A-Za-z]:[\\/]`)

// ComecaComoCaminho diz se o texto é o caminho completo de um arquivo, como os que são
// arrastados para o terminal.
func ComecaComoCaminho(texto string) bool {
	texto = strings.TrimLeft(texto, ` '"`)
	return strings.HasPrefix(texto, "/") || strings.HasPrefix(texto, "~/") || strings.HasPrefix(texto, "file://") || letraDeDisco.MatchString(texto)
}

// LerArquivos entende um texto como "curriculo: /a/cv.pdf | foto: /a/eu.png". Sem o
// nome do campo, vale "arquivo".
func LerArquivos(texto string) (map[string]string, error) {
	lidos := map[string]string{}
	for _, parte := range strings.Split(texto, separador) {
		if strings.TrimSpace(parte) == "" {
			continue
		}
		campo, caminho := campoPadrao, parte
		if !ComecaComoCaminho(parte) {
			var achou bool
			campo, caminho, achou = strings.Cut(parte, ":")
			campo = strings.TrimSpace(campo)
			if !achou || campo == "" || strings.TrimSpace(caminho) == "" {
				return nil, errors.New("Arquivo é campo: caminho")
			}
		}
		base := campo
		for n := 2; lidos[campo] != ""; n++ {
			campo = fmt.Sprint(base, n)
		}
		completo, err := CaminhoCompleto(caminho)
		if err != nil {
			return nil, errors.New("Não achei esse arquivo.")
		}
		lidos[campo] = completo
	}
	return lidos, nil
}

// EscreverArquivos faz o contrário de LerArquivos.
func EscreverArquivos(arquivos map[string]string) string { return EscreverCabecalhos(arquivos) }

// validarArquivos confere o que não depende de o arquivo existir.
func (r Requisicao) validarArquivos() error {
	if len(r.Arquivos) == 0 {
		return nil
	}
	if !AceitaArquivos(r.Metodo) {
		return errors.New("Arquivo vai com POST ou PUT.")
	}
	for campo, caminho := range r.Arquivos {
		if strings.TrimSpace(campo) == "" || strings.TrimSpace(caminho) == "" {
			return errors.New("Arquivo é campo: caminho")
		}
	}
	// O corpo vira os outros campos do formulário, então precisa ter nomes.
	if len(r.Corpo) > 0 && strings.TrimSpace(string(r.Corpo))[0] != '{' {
		return errors.New("Com arquivo, o corpo é um { }")
	}
	return nil
}

// AceitaArquivos diz se o método costuma enviar dados.
func AceitaArquivos(metodo string) bool {
	return metodo == "POST" || metodo == "PUT" || metodo == "PATCH"
}
