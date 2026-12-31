package carga

import (
	"encoding/csv"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	formatoNoNome = "2006-01-02_15-04-05.000" // começo do nome do arquivo
	formatoNoCSV  = "2006-01-02 15:04:05.000"
	maximoDoTeste = 25 * time.Hour // o mais longo tem 24, e o resto é a espera do fim
	totalDeFaixas = 30
	folgaDaRodada = 50 * time.Millisecond // uma rodada pode começar um pouco antes da hora
)

// Registro é um teste salvo.
type Registro struct {
	Nome    string
	Quando  time.Time
	Arquivo string
}

// ListarTestes devolve os testes da pasta, do mais novo para o mais antigo. Outros
// arquivos são ignorados.
func ListarTestes(pasta string) ([]Registro, error) {
	itens, err := os.ReadDir(pasta)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil // ela só é criada no primeiro teste
	}
	if err != nil {
		return nil, errors.New("Não consegui abrir a pasta.")
	}
	var lista []Registro
	for _, item := range itens {
		nome, ehCSV := strings.CutSuffix(item.Name(), ".csv")
		if !ehCSV || item.IsDir() || len(nome) <= len(formatoNoNome)+1 {
			continue
		}
		quando, err := time.ParseInLocation(formatoNoNome, nome[:len(formatoNoNome)], time.Local)
		if err != nil {
			continue
		}
		// Um nome de arquivo pode ter códigos que mexeriam no terminal.
		limpo := strings.Map(func(r rune) rune {
			if unicode.IsPrint(r) {
				return r
			}
			return -1
		}, nome[len(formatoNoNome)+1:])
		lista = append(lista, Registro{Nome: limpo, Quando: quando, Arquivo: filepath.Join(pasta, item.Name())})
	}
	slices.SortStableFunc(lista, func(a, b Registro) int { return b.Quando.Compare(a.Quando) })
	return lista, nil
}

// Analise é o que se tira de um teste salvo. Os tempos são só das que tiveram resposta.
type Analise struct {
	Concluidas    int
	Erros         int
	PorCodigo     map[int]int // o código 0 conta as que ficaram sem resposta
	Media, Maxima time.Duration
	P50, P95, P99 time.Duration // 50%, 95% e 99% das respostas levaram até isso
	Duracao       time.Duration
	Segundos      []Segundo
	Faixas        []int // quantas respostas em cada fatia de 0 até o P99
}

// Segundo é um ponto dos gráficos.
type Segundo struct {
	P50, P95          time.Duration // das que começaram nele
	Respostas, Falhas int           // das que terminaram nele
}

type linhaDoCSV struct {
	inicio  time.Time
	duracao time.Duration
	codigo  int
}

// LerTeste lê o CSV de um teste e calcula a análise.
func LerTeste(arquivo string) (Analise, error) {
	f, err := os.Open(arquivo)
	if err != nil {
		return Analise{}, errors.New("Não consegui abrir isso.")
	}
	defer f.Close()
	linhas, err := lerLinhasDoCSV(f)
	if err != nil {
		return Analise{}, err
	}
	return analisar(linhas)
}

func lerLinhasDoCSV(f io.Reader) ([]linhaDoCSV, error) {
	estranho := errors.New("Esse CSV não é do Herbus.")
	leitor := csv.NewReader(f)
	leitor.Comma, leitor.ReuseRecord = ';', true
	titulos, err := leitor.Read()
	if err != nil {
		return nil, estranho
	}
	// Pelo título, porque os arquivos antigos têm menos colunas.
	inicio, tempo := slices.Index(titulos, "inicio"), slices.Index(titulos, "tempo_ms")
	codigo, resultado := slices.Index(titulos, "codigo"), slices.Index(titulos, "resultado")
	if min(inicio, tempo, codigo, resultado) < 0 {
		return nil, estranho
	}
	var linhas []linhaDoCSV
	for {
		campos, err := leitor.Read()
		if err == io.EOF {
			return linhas, nil
		}
		if err != nil {
			// Se o programa caiu no meio, a última linha pode estar pela metade.
			if len(linhas) > 0 {
				return linhas, nil
			}
			return nil, estranho
		}
		if campos[resultado] == interrompida {
			continue
		}
		var l linhaDoCSV
		var erroNoInicio, erroNoCodigo error
		l.inicio, erroNoInicio = time.ParseInLocation(formatoNoCSV, campos[inicio], time.Local)
		ms, erroNoTempo := strconv.ParseFloat(strings.Replace(campos[tempo], ",", ".", 1), 64)
		if campos[codigo] != "" {
			l.codigo, erroNoCodigo = strconv.Atoi(campos[codigo])
		}
		if errors.Join(erroNoInicio, erroNoTempo, erroNoCodigo) != nil || !(ms >= 0 && ms <= float64(maximoDoTeste.Milliseconds())) {
			return nil, estranho
		}
		l.duracao = time.Duration(ms * float64(time.Millisecond))
		linhas = append(linhas, l)
	}
}

func analisar(linhas []linhaDoCSV) (Analise, error) {
	if len(linhas) == 0 {
		return Analise{}, errors.New("Esse teste está vazio.")
	}
	comeco, fim := linhas[0].inicio, linhas[0].inicio
	for _, l := range linhas {
		if l.inicio.Before(comeco) {
			comeco = l.inicio
		}
		if ate := l.inicio.Add(l.duracao); ate.After(fim) {
			fim = ate
		}
	}
	a := Analise{Concluidas: len(linhas), PorCodigo: map[int]int{}}
	if fim.Sub(comeco) > maximoDoTeste {
		return Analise{}, errors.New("As datas não fazem sentido.")
	}
	segundo := func(t time.Time) int { return int((t.Sub(comeco) + folgaDaRodada) / time.Second) }

	a.Segundos = make([]Segundo, segundo(fim)+1)
	a.Duracao = time.Duration(len(a.Segundos)) * time.Second // a última rodada também dura um
	temposDoSegundo := make([][]time.Duration, len(a.Segundos))
	var tempos []time.Duration
	for _, l := range linhas {
		a.PorCodigo[l.codigo]++
		no := &a.Segundos[segundo(l.inicio.Add(l.duracao))]
		if (Resultado{Codigo: l.codigo}).falhou() {
			a.Erros++
			no.Falhas++
		}
		if l.codigo == 0 {
			continue
		}
		no.Respostas++
		tempos = append(tempos, l.duracao)
		s := segundo(l.inicio)
		temposDoSegundo[s] = append(temposDoSegundo[s], l.duracao)
	}
	for i, t := range temposDoSegundo {
		slices.Sort(t)
		a.Segundos[i].P50, a.Segundos[i].P95 = percentil(t, 50), percentil(t, 95)
	}
	if len(tempos) == 0 {
		return a, nil
	}
	slices.Sort(tempos)
	a.P50, a.P95, a.P99 = percentil(tempos, 50), percentil(tempos, 95), percentil(tempos, 99)
	a.Media, a.Maxima = media(tempos), tempos[len(tempos)-1]
	a.Faixas = make([]int, totalDeFaixas)
	for _, t := range tempos {
		if t > a.P99 {
			break
		}
		a.Faixas[min(totalDeFaixas-1, int(int64(totalDeFaixas)*int64(t)/max(1, int64(a.P99))))]++
	}
	return a, nil
}

// percentil é o tempo que p% das respostas não passaram. Os tempos já estão em ordem.
func percentil(tempos []time.Duration, p int) time.Duration {
	if len(tempos) == 0 {
		return 0
	}
	return tempos[int(math.Ceil(float64(p*len(tempos))/100))-1]
}

func media(tempos []time.Duration) time.Duration {
	var soma time.Duration
	for _, t := range tempos {
		soma += t
	}
	return soma / time.Duration(len(tempos))
}
