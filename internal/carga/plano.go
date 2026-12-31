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
	limiteLocal = 1000
	limiteFora  = 50
)

// Plano é o teste pedido: o total de requisições, distribuído ao longo da duração.
type Plano struct {
	Requisicao requisicao.Requisicao
	Total      int
	Duracao    time.Duration
}

// Validar explica o que impede o teste, em um texto que cabe na fala da personagem.
func (p Plano) Validar() error {
	if err := p.Requisicao.Validar(); err != nil {
		return err
	}
	limite := limiteFora
	if Local(p.Requisicao.URL) {
		limite = limiteLocal
	}
	switch {
	case p.Total <= 0:
		return errors.New("Falta o tamanho do teste.")
	case p.Total > MaximoDeRequisicoes:
		return errors.New("O tamanho passou do limite.")
	case p.Duracao <= 0:
		return errors.New("Falta o tempo do teste.")
	case p.PorSegundo() > float64(limite):
		return fmt.Errorf("O limite é %d por segundo.", limite)
	}
	return nil
}

// PorSegundo é o ritmo do teste.
func (p Plano) PorSegundo() float64 {
	if p.Duracao <= 0 {
		return 0
	}
	return float64(p.Total) / p.Duracao.Seconds()
}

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
