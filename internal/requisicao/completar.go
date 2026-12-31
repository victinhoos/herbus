package requisicao

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"
)

// segredos não são postos na URL sozinhos, porque ela aparece no CSV e nos registros
// do servidor.
var segredos = []string{"senha", "password", "token", "secret", "segredo"}

// UsaDados diz se a requisição tem alguma tag do arquivo. Sem nenhuma, importar não
// muda nada no que é enviado.
func (r Requisicao) UsaDados(dados Dados) bool {
	campos := dados.Campos()
	_, resto := separarServidor(r.URL)
	textos := []string{resto, string(r.Corpo)}
	for _, valor := range r.Cabecalhos {
		textos = append(textos, valor)
	}
	for _, texto := range textos {
		for _, achada := range padraoDeTag.FindAllStringIndex(texto, -1) {
			de, ate := achada[0], achada[1]
			if (de == 0 || !fazParteDeEndereco(texto[de-1])) && slices.Contains(campos, texto[de+1:ate]) {
				return true
			}
		}
	}
	return false
}

// Completar põe os campos do arquivo na requisição: no corpo, para os métodos que
// enviam dados, ou na URL. O que o usuário já escreveu não é trocado.
func (r Requisicao) Completar(dados Dados) Requisicao {
	if len(dados) == 0 || r.UsaDados(dados) {
		return r
	}
	switch r.Metodo {
	case "POST", "PUT", "PATCH":
		if len(r.Corpo) > 0 {
			return r
		}
		corpo := map[string]string{}
		for _, campo := range dados.Campos() {
			corpo[campo] = "@" + campo
		}
		r.Corpo, _ = json.Marshal(corpo) // só textos: sempre dá certo
		return r
	}
	var busca []string
	for _, campo := range dados.Campos() {
		segredo := slices.ContainsFunc(segredos, func(s string) bool { return strings.Contains(strings.ToLower(campo), s) })
		if !segredo {
			busca = append(busca, url.QueryEscape(campo)+"=@"+campo)
		}
	}
	if len(busca) == 0 {
		return r
	}
	endereco, ancora, temAncora := strings.Cut(r.URL, "#")
	juncao := "?"
	if strings.Contains(endereco, "?") {
		juncao = "&"
	}
	r.URL = endereco + juncao + strings.Join(busca, "&")
	if temAncora {
		r.URL += "#" + ancora
	}
	return r
}
