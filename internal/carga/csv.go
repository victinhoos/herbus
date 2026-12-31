package carga

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"herbus/internal/requisicao"
)

// arquivo é o CSV do teste, com uma linha por requisição.
type arquivo struct {
	nome   string
	f      *os.File
	csv    *csv.Writer
	metodo string
}

// criarArquivo usa ponto e vírgula e vírgula decimal, como as planilhas em português.
func criarArquivo(pasta string, r requisicao.Requisicao, agora time.Time) (*arquivo, error) {
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		return nil, err
	}
	nome := filepath.Join(pasta, agora.Format("2006-01-02_15-04-05.000")+"_"+paraNome(r.Nome)+".csv")
	// Só o usuário lê, porque a URL pode ter um token.
	f, err := os.OpenFile(nome, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	a := &arquivo{nome: nome, f: f, csv: csv.NewWriter(f), metodo: r.Metodo}
	a.csv.Comma = ';'
	a.csv.Write([]string{"numero", "inicio", "metodo", "url", "tempo_ms", "codigo", "resultado", "tags"})
	return a, a.gravar()
}

func (a *arquivo) escrever(r Resultado) error {
	codigo := ""
	if r.Codigo > 0 {
		codigo = strconv.Itoa(r.Codigo)
	}
	ms := strconv.FormatFloat(float64(r.Duracao.Microseconds())/1000, 'f', 3, 64)
	return a.csv.Write([]string{
		strconv.Itoa(r.Numero),
		r.Inicio.Format("2006-01-02 15:04:05.000"),
		a.metodo,
		r.URL,
		strings.Replace(ms, ".", ",", 1),
		codigo,
		r.Descricao(),
		r.Tags,
	})
}

// gravar manda para o disco o que ainda está na memória.
func (a *arquivo) gravar() error {
	a.csv.Flush()
	return a.csv.Error()
}

// paraNome deixa só letras, números e hifens, para servir de nome de arquivo.
func paraNome(texto string) string {
	partes := strings.FieldsFunc(strings.ToLower(texto), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	letras := []rune(strings.Join(partes, "-"))
	if len(letras) == 0 {
		return "teste"
	}
	return string(letras[:min(len(letras), 40)])
}
