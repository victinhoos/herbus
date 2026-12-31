package requisicao

import (
	"encoding/json"
	"testing"
)

func TestLerCSV(t *testing.T) {
	casos := []struct{ nome, conteudo, quer string }{
		{"com virgula", "email,cpf\na@x.com,007\n", `[{"cpf":"007","email":"a@x.com"}]`},
		{"aspas soltas", "\ufeffemail;nome completo\r\na@x.com;Zé, o \"\"\r\n", ""},
		{"ponto e virgula", "\ufeffemail;nome completo\r\na@x.com;Zé, da Silva\r\n", `[{"email":"a@x.com","nome_completo":"Zé, da Silva"}]`},
		{"latin-1", "nome\nJos\xe9\n", `[{"nome":"José"}]`},
		{"so e-mails", "a@x.com\nb@x.com\n", `[{"email":"a@x.com"},{"email":"b@x.com"}]`},
		{"e-mails com titulo", "email\na@x.com\n\nb@x.com", `[{"email":"a@x.com"},{"email":"b@x.com"}]`},
		{"numero", "idade:numero,nome\n30,Ana\n,Bia\n", `[{"idade":30,"nome":"Ana"},{"idade":null,"nome":"Bia"}]`},
		{"linha curta", "a,b\n1\n", `[{"a":"1","b":""}]`},
		{"aspas", "a,b\n\"x,1\",\"diz \"\"oi\"\"\"\n", `[{"a":"x,1","b":"diz \"oi\""}]`},
		{"numero errado", "idade:numero\ntrinta\n", ""},
		{"so titulos", "email,nome\n", ""},
		{"vazio", "", ""},
		{"foto", "\x89PNG\r\n\x1a\n\x00\x00", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dados, err := lerCSV([]byte(c.conteudo))
			if (err != nil) != (c.quer == "") {
				t.Fatalf("dados %v, erro %v", dados, err)
			}
			if veio, _ := json.Marshal(dados); err == nil && string(veio) != c.quer {
				t.Errorf("veio %s, quer %s", veio, c.quer)
			}
		})
	}
}
