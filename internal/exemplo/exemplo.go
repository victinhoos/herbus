// Package exemplo é uma API "Hello World" que abre junto com o Herbus, para dar para
// testar o programa sem ter uma API.
package exemplo

import (
	"io"
	"net"
	"net/http"
	"time"

	"herbus/internal/requisicao"
)

// A porta é fixa porque o endereço fica salvo na lista de requisições.
const porta = "8099"

// Requisicoes é a lista de quem abre o Herbus pela primeira vez.
func Requisicoes() []requisicao.Requisicao {
	return []requisicao.Requisicao{{
		Nome:   "Hello World",
		Metodo: http.MethodGet,
		URL:    "http://localhost:" + porta + "/",
	}}
}

// EhExemplo reconhece a requisição que vem pronta. Se o usuário mudar o nome, o método
// ou o endereço, ela passa a ser dele.
func EhExemplo(r requisicao.Requisicao) bool {
	pronta := Requisicoes()[0]
	return r.Nome == pronta.Nome && r.Metodo == pronta.Metodo && r.URL == pronta.URL
}

// Limpar solta os arquivos que versões antigas ligavam ao exemplo.
func Limpar(lista []requisicao.Requisicao) {
	for i := range lista {
		if EhExemplo(lista[i]) {
			lista[i].Dados = ""
		}
	}
}

// Iniciar abre a API e devolve o controle na hora. Ela fecha junto com o programa.
func Iniciar() error {
	// Só este computador acessa: sem o 127.0.0.1, ela ficaria aberta para a rede.
	escuta, err := net.Listen("tcp", "127.0.0.1:"+porta)
	if err != nil {
		return err
	}
	servidor := &http.Server{Handler: rotas(), ReadHeaderTimeout: 5 * time.Second}
	go servidor.Serve(escuta)
	return nil
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	// O {$} aceita só a raiz. Os outros caminhos respondem 404.
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		// Sem ler o que chegou, o envio de um arquivo grande seria cortado no meio.
		io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, 100<<20))
		io.WriteString(w, "Hello World\n")
	})
	return mux
}
