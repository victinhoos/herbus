// Package carga dispara as requisições de um teste, mede cada uma e guarda tudo em
// um arquivo CSV.
//
//   - plano.go: o que foi pedido e os limites
//   - teste.go: o disparo e a contagem
//   - chamada.go: uma requisição HTTP
//   - envio.go: o corpo, em JSON ou com arquivos
//   - csv.go: o arquivo
//   - saude.go: como a API está aguentando
//   - historico.go: a leitura dos testes salvos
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

	// Recomendado é até quantas por segundo o computador aguenta sem sofrer. Acima
	// disso, o teste roda, mas pode travar a máquina e medir ela em vez da API.
	Recomendado = 1000

	// Fora do computador, o teste pode derrubar o serviço dos outros ou parecer um
	// ataque, então há um limite por segundo.
	limiteFora     = 50
	pesoLimiteFora = 10 << 20 // bytes de arquivos por segundo

	pesoRecomendado = 100 << 20
)

// Plano é o teste pedido: a cada segundo da duração, dispara PorSegundo vezes cada uma
// das chamadas, todas ao mesmo tempo.
type Plano struct {
	Chamadas   []Chamada
	PorSegundo int // de cada uma
	Duracao    time.Duration
}

// Chamada é uma requisição do teste.
type Chamada struct {
	Requisicao requisicao.Requisicao
	Dados      requisicao.Dados // valores para as tags; nil usa só as prontas
	Anexos     []requisicao.Anexo
}

// Validar explica o que impede o teste, em um texto que cabe na fala da personagem.
func (p Plano) Validar() error {
	if len(p.Chamadas) == 0 {
		return errors.New("Falta escolher a requisição.")
	}
	for _, c := range p.Chamadas {
		if err := c.Requisicao.Validar(); err != nil {
			return err
		}
	}
	// O limite vale para a soma: juntar requisições não pode ser um jeito de passar dele.
	fora := !p.Local()
	switch {
	case p.PorSegundo <= 0:
		return errors.New("Falta o tamanho do teste.")
	case p.Duracao <= 0:
		return errors.New("Falta o tempo do teste.")
	case fora && p.porRodada() > limiteFora && len(p.Chamadas) > 1:
		return fmt.Errorf("O limite é %d de cada.", limiteFora/len(p.Chamadas))
	case fora && p.porRodada() > limiteFora:
		return fmt.Errorf("O limite é %d por segundo.", limiteFora)
	case fora && p.Peso() > pesoLimiteFora:
		return fmt.Errorf("O limite é %d MB por segundo.", pesoLimiteFora>>20)
	case p.Total() > MaximoDeRequisicoes:
		return errors.New("Passou de 1 milhão no total.")
	}
	return nil
}

// Total é quantas requisições o teste dispara até o fim.
func (p Plano) Total() int { return p.porRodada() * p.rodadas() }

// Peso é quantos bytes de arquivos saem por segundo.
func (p Plano) Peso() int64 {
	var total int64
	for _, c := range p.Chamadas {
		for _, a := range c.Anexos {
			total += int64(len(a.Conteudo))
		}
	}
	return total * int64(p.PorSegundo)
}

// Pesado diz se são arquivos demais por segundo.
func (p Plano) Pesado() bool { return p.Peso() > pesoRecomendado }

// Exagerado diz se passa do recomendado, somando todas as chamadas.
func (p Plano) Exagerado() bool { return p.porRodada() > Recomendado }

func (p Plano) porRodada() int { return p.PorSegundo * len(p.Chamadas) }

func (p Plano) rodadas() int { return int(p.Duracao / time.Second) }

// Local diz se todas as chamadas são para este computador.
func (p Plano) Local() bool {
	for _, c := range p.Chamadas {
		if !Local(c.Requisicao.URL) {
			return false
		}
	}
	return true
}

// nome junta os nomes das requisições.
func (p Plano) nome() string {
	var nomes []string
	for _, c := range p.Chamadas {
		nomes = append(nomes, c.Requisicao.Nome)
	}
	return strings.Join(nomes, " e ")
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
