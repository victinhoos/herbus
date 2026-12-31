package requisicao

import (
	"encoding/json"
	"testing"
)

func TestCompletar(t *testing.T) {
	dados, err := lerLinhas([]byte(`[{"email": "a@x.com", "idade": 3, "senha": "1"}]`))
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct{ nome, metodo, url, corpo, queURL, queCorpo string }{
		{"get vai na url, sem a senha", "GET", "http://a/", "", "http://a/?email=@email&idade=@idade", ""},
		{"get que ja tem busca", "GET", "http://a/?p=1#fim", "", "http://a/?p=1&email=@email&idade=@idade#fim", ""},
		{"post vai no corpo", "POST", "http://a/", "", "http://a/", `{"email":"@email","idade":"@idade","senha":"@senha"}`},
		{"corpo escrito nao muda", "POST", "http://a/", `{"x":1}`, "http://a/", `{"x":1}`},
		{"ja usa uma tag", "GET", "http://a/?e=@email", "", "http://a/?e=@email", ""},
		{"endereco de verdade nao e tag", "GET", "http://a/?e=ana@email", "", "http://a/?e=ana@email&email=@email&idade=@idade", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := Requisicao{Metodo: c.metodo, URL: c.url, Corpo: json.RawMessage(c.corpo)}.Completar(dados)
			if r.URL != c.queURL || string(r.Corpo) != c.queCorpo {
				t.Errorf("URL %s, corpo %s", r.URL, r.Corpo)
			}
		})
	}
}
