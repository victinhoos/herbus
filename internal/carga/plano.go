// Package carga dispara as requisições de um teste, mede cada uma e guarda tudo em
// um arquivo CSV.
//
//   - plano.go: o que foi pedido e os limites
//   - teste.go: o disparo e a contagem
//   - chamada.go: uma requisição HTTP
//   - csv.go: o arquivo
package carga

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"herbus/internal/requisicao"
)

const (
	MaximoDeRequisicoes = 1_000_000

	// Limites por segundo. Fora do computador, o teste pode derrubar o serviço dos
	// outros ou parecer um ataque, então o limite é bem menor.
	LimiteLocal = 1000
	limiteFora  = 50
)

// Plano é o teste pedido: a cada segundo da duração, dispara PorSegundo requisições
// ao mesmo tempo.
type Plano struct {
	Requisicao requisicao.Requisicao
	Dados      requisicao.Dados // valores para as tags; nil usa só as prontas
	PorSegundo int
	Duracao    time.Duration
}

// Validar explica o que impede o teste, em um texto que cabe na fala da personagem.
func (p Plano) Validar() error {
	if err := p.Requisicao.Validar(); err != nil {
		return err
	}
	limite := limiteFora
	if Local(p.Requisicao.URL) {
		limite = LimiteLocal
	}
	switch {
	case p.PorSegundo <= 0:
		return errors.New("Falta o tamanho do teste.")
	case p.Duracao <= 0:
		return errors.New("Falta o tempo do teste.")
	case p.PorSegundo > limite:
		return fmt.Errorf("O limite é %d por segundo.", limite)
	case p.Total() > MaximoDeRequisicoes:
		return errors.New("Passou de 1 milhão no total.")
	}
	return nil
}

// Total é quantas requisições o teste dispara até o fim.
func (p Plano) Total() int { return p.PorSegundo * p.rodadas() }

func (p Plano) rodadas() int { return int(p.Duracao / time.Second) }

// Local diz se o endereço é deste computador.
func Local(endereco string) bool {
	u, err := url.Parse(endereco)
	if err != nil {
		return false
	}
	nome := strings.ToLower(u.Hostname())
	if nome == "localhost" || strings.HasSuffix(nome, ".localhost") {
		return true
	}
	ip := net.ParseIP(nome)
	return ip != nil && ip.IsLoopback()
}
