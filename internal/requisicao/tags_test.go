package requisicao

import (
	"encoding/json"
	"regexp"
	"testing"
)

func TestPreencher(t *testing.T) {
	casos := []struct{ nome, url, cabecalho, corpo, queURL, queCabecalho, queCorpo string }{
		{"email aleatorio", "http://a/", "", `{"email":"@aleatorio@outlook.com"}`,
			`http://a/`, ``, `\{"email":"[a-z][a-z0-9]{9}@outlook\.com"\}`},
		{"endereco de verdade nao muda", "http://a/", "", `{"email":"ana@email.com"}`,
			`http://a/`, ``, `\{"email":"ana@email\.com"\}`},
		{"tag que nao existe nao muda", "http://a/", "", `{"x":"@outra @ids @idA"}`,
			`http://a/`, ``, `\{"x":"@outra @ids @idA"\}`},
		{"numero perde as aspas", "http://a/", "", `{"idade": "@numero", "id": "n-@id @id"}`,
			`http://a/`, ``, `\{"idade": \d+, "id": "n-@id 7"\}`},
		{"chave continua com aspas", "http://a/", "", `{"@id" : "x"}`,
			`http://a/`, ``, `\{"7" : "x"\}`},
		{"url e cabecalho", "http://a/u/@id?n=@nome", "@uuid", "",
			`http://a/u/7\?n=[A-Z][a-z]+`, `[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}`, ``},
		{"servidor nunca muda", "http://@email/x", "", "", `http://@email/x`, ``, ``},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			original := Requisicao{URL: c.url, Cabecalhos: map[string]string{"X": c.cabecalho}, Corpo: json.RawMessage(c.corpo)}
			r, _ := original.Preencher(7, nil)
			for _, par := range [][2]string{{r.URL, c.queURL}, {r.Cabecalhos["X"], c.queCabecalho}, {string(r.Corpo), c.queCorpo}} {
				if !regexp.MustCompile("^" + par[1] + "$").MatchString(par[0]) {
					t.Errorf("veio %q, quer %s", par[0], par[1])
				}
			}
			if c.corpo != "" && !json.Valid(r.Corpo) {
				t.Errorf("o corpo deixou de ser JSON: %s", r.Corpo)
			}
			if original.URL != c.url || original.Cabecalhos["X"] != c.cabecalho {
				t.Error("a requisição original não deveria mudar")
			}
		})
	}
}

func TestTagRepetidaTemOMesmoValor(t *testing.T) {
	r := Requisicao{URL: "http://a/", Corpo: json.RawMessage(`["@email","@email"]`)}
	cheia, usados := r.Preencher(1, nil)
	var emails []string
	if err := json.Unmarshal(cheia.Corpo, &emails); err != nil || emails[0] != emails[1] || usados != "@email="+emails[0] {
		t.Errorf("corpo %s, usados %q, erro %v", cheia.Corpo, usados, err)
	}
	if outra, _ := r.Preencher(2, nil); string(outra.Corpo) == string(cheia.Corpo) {
		t.Error("cada requisição deveria ter um valor novo")
	}
}
