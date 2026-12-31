package carga

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"herbus/internal/requisicao"
)

const esperaMaxima = 10 * time.Second // por uma resposta

const interrompida = "interrompida" // o usuário parou o teste antes da resposta

// Resultado é o que aconteceu com uma requisição.
type Resultado struct {
	Numero  int // ordem de envio, a partir de 1
	Chamada int // qual das do plano
	Nome    string
	Metodo  string
	Inicio  time.Time
	Duracao time.Duration
	Codigo  int    // 0 se não houve resposta completa
	Falha   string // por que não houve
	URL     string // com as tags já trocadas
	Tags    string // os valores usados
}

// falhou vale para as sem resposta e para os códigos 4xx e 5xx.
func (r Resultado) falhou() bool { return r.Codigo == 0 || r.Codigo >= 400 }

// Descricao é o resultado em palavras, como "Not Found" para o código 404.
func (r Resultado) Descricao() string {
	if r.Falha != "" {
		return r.Falha
	}
	if texto := http.StatusText(r.Codigo); texto != "" {
		return texto
	}
	return "código desconhecido"
}

func novoCliente() *http.Client {
	transporte := http.DefaultTransport.(*http.Transport).Clone()
	// Reaproveita as conexões: abrir uma por requisição mediria a rede, e não a API.
	transporte.MaxIdleConns, transporte.MaxIdleConnsPerHost = simultaneas, simultaneas
	return &http.Client{
		Transport: transporte,
		Timeout:   esperaMaxima,
		// Não segue redirecionamentos: o 301 é o resultado, e assim o teste nunca vai
		// parar em um endereço que o usuário não escolheu.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// montar prepara a requisição HTTP.
func montar(ctx context.Context, r requisicao.Requisicao, anexos []requisicao.Anexo) (*http.Request, error) {
	corpo, err := montarEnvio(r.Corpo, anexos)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, r.Metodo, r.URL, nil)
	if err != nil {
		return nil, err
	}
	if corpo.tipo != "" {
		req.Header.Set("Content-Type", corpo.tipo)
		req.Body, req.ContentLength = corpo.abrir(), corpo.tamanho()
		// Para tentar de novo se o servidor fechar uma conexão reaproveitada.
		req.GetBody = func() (io.ReadCloser, error) { return corpo.abrir(), nil }
	}
	for nome, valor := range r.Cabecalhos {
		if strings.EqualFold(nome, "Host") {
			req.Host = valor // o Go ignora o Host dos cabeçalhos
			continue
		}
		if len(anexos) > 0 && strings.EqualFold(nome, "Content-Type") {
			continue // o do formulário diz onde cada arquivo começa
		}
		req.Header.Set(nome, valor)
	}
	return req, nil
}

// chamar troca as tags, faz uma requisição e mede até o fim da resposta. A vez conta
// só as dessa chamada: assim cada uma usa todas as linhas dos seus dados.
func chamar(ctx context.Context, cliente *http.Client, c Chamada, vez int) Resultado {
	r, usadas := c.Requisicao.Preencher(vez, c.Dados)
	res := Resultado{Nome: r.Nome, Metodo: r.Metodo, URL: r.URL, Tags: usadas, Inicio: time.Now()}
	req, err := montar(ctx, r, c.Anexos)
	if err == nil {
		var resposta *http.Response
		if resposta, err = cliente.Do(req); err == nil {
			_, err = io.Copy(io.Discard, resposta.Body)
			resposta.Body.Close()
			res.Codigo = resposta.StatusCode
		}
	}
	res.Duracao = time.Since(res.Inicio)
	if err != nil {
		res.Codigo, res.Falha = 0, explicar(ctx, err)
	}
	return res
}

func explicar(ctx context.Context, err error) string {
	var dns *net.DNSError
	var rede net.Error
	switch {
	case ctx.Err() != nil:
		return interrompida
	case errors.As(err, &rede) && rede.Timeout():
		return "tempo esgotado"
	case errors.As(err, &dns):
		return "servidor não encontrado"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "conexão recusada"
	case errors.Is(err, syscall.ECONNRESET), errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "conexão interrompida"
	}
	var daURL *url.Error
	if errors.As(err, &daURL) {
		err = daURL.Err // sem repetir a URL
	}
	return err.Error()
}
