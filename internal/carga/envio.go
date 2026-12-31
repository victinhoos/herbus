package carga

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"mime/multipart"
	"net/textproto"
	"slices"

	"herbus/internal/requisicao"
)

// envio é o corpo de uma requisição, em pedaços. Os arquivos não são copiados: todas as
// requisições leem os mesmos bytes, ou 2000 PDFs ao mesmo tempo acabariam com a memória.
type envio struct {
	pedacos [][]byte
	tipo    string // Content-Type; "" se não há corpo
}

func (e envio) abrir() io.ReadCloser {
	leitores := make([]io.Reader, len(e.pedacos))
	for i, p := range e.pedacos {
		leitores[i] = bytes.NewReader(p)
	}
	return io.NopCloser(io.MultiReader(leitores...))
}

func (e envio) tamanho() int64 {
	total := 0
	for _, p := range e.pedacos {
		total += len(p)
	}
	return int64(total)
}

// montarEnvio escreve o corpo como JSON ou, se houver arquivos, como um formulário.
func montarEnvio(corpo json.RawMessage, anexos []requisicao.Anexo) (envio, error) {
	if len(anexos) > 0 {
		return montarFormulario(corpo, anexos)
	}
	if len(corpo) == 0 {
		return envio{}, nil
	}
	var compacto bytes.Buffer // sem os recuos do arquivo
	if err := json.Compact(&compacto, corpo); err != nil {
		return envio{}, err
	}
	return envio{[][]byte{compacto.Bytes()}, "application/json"}, nil
}

// montarFormulario usa o multipart/form-data, o mesmo de uma página com um botão de
// escolher arquivo. Os campos vão antes, porque algumas APIs só os leem assim.
func montarFormulario(corpo json.RawMessage, anexos []requisicao.Anexo) (envio, error) {
	campos := map[string]json.RawMessage{}
	if len(corpo) > 0 {
		if err := json.Unmarshal(corpo, &campos); err != nil {
			return envio{}, err
		}
	}
	var pedacos [][]byte
	var texto bytes.Buffer
	formulario := multipart.NewWriter(&texto)
	fechar := func() {
		pedacos = append(pedacos, bytes.Clone(texto.Bytes()))
		texto.Reset()
	}
	for _, nome := range slices.Sorted(maps.Keys(campos)) {
		if string(campos[nome]) == "null" {
			continue
		}
		if err := formulario.WriteField(nome, comoTexto(campos[nome])); err != nil {
			return envio{}, err
		}
	}
	for _, a := range anexos {
		cabecalho := textproto.MIMEHeader{}
		cabecalho.Set("Content-Disposition", multipart.FileContentDisposition(a.Campo, a.Nome))
		cabecalho.Set("Content-Type", a.Tipo)
		if _, err := formulario.CreatePart(cabecalho); err != nil {
			return envio{}, err
		}
		fechar()
		pedacos = append(pedacos, a.Conteudo)
	}
	if err := formulario.Close(); err != nil {
		return envio{}, err
	}
	fechar()
	return envio{pedacos, formulario.FormDataContentType()}, nil
}

// comoTexto tira as aspas dos textos. Um número, lista ou objeto vai como está no JSON.
func comoTexto(valor json.RawMessage) string {
	var texto string
	if json.Unmarshal(valor, &texto) == nil {
		return texto
	}
	var compacto bytes.Buffer
	if json.Compact(&compacto, valor) != nil {
		return string(valor)
	}
	return compacto.String()
}
