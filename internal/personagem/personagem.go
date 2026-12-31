// Package personagem desenha a garota do Herbus e suas expressões.
//
// Ela é um desenho vetorial original, em alto contraste: a pele é um bloco
// claro, os traços são cortes escuros e o cabelo preto só aparece pelos reflexos.
//
//   - rosto.go e expressao.go: o rosto e o que muda em cada humor
//   - cabelo.go e vento.go: a franja, o cabelo longo e o balanço
//   - tela.go e formas.go: curvas e preenchimento
package personagem

import "herbus/internal/braille"

// Humor é a expressão da personagem.
type Humor int

const (
	Neutra       Humor = iota
	Dormindo           // ninguém mexe no programa
	Focada             // teste em andamento
	Feliz              // API respondeu bem
	Preocupada         // API lenta
	Assustada          // muitos erros
	Triste             // API fora do ar
	Morta              // a API caiu durante o teste
	totalHumores       // sempre por último: conta quantos existem
)

var textos = [totalHumores]struct{ nome, situacao, fala string }{
	Neutra:     {"Neutra", "Aguardando", "Oi! O que vamos fazer?"},
	Dormindo:   {"Dormindo", "Sem atividade", "Zzz..."},
	Focada:     {"Focada", "Teste em andamento", "Hora de testar!"},
	Feliz:      {"Feliz", "API respondendo bem", "Tudo certo por aqui!"},
	Preocupada: {"Preocupada", "API lenta", "Hmm, está demorando..."},
	Assustada:  {"Assustada", "Muitos erros", "Ei, quantos erros!"},
	Triste:     {"Triste", "API fora do ar", "Ela não responde..."},
	Morta:      {"Morta", "API caiu no teste", "Essa API me matou..."},
}

func (h Humor) String() string   { return textos[h].nome }
func (h Humor) Situacao() string { return textos[h].situacao }
func (h Humor) Fala() string     { return textos[h].fala }

// Proximo devolve o humor seguinte, voltando ao primeiro no fim.
func (h Humor) Proximo() Humor { return (h + 1) % totalHumores }

// Anterior devolve o humor anterior, indo ao último a partir do primeiro.
func (h Humor) Anterior() Humor { return (h + totalHumores - 1) % totalHumores }

// Medidas do desenho, na unidade em que ele foi feito.
const (
	larguraTotal = 215 // do rosto até a ponta do cabelo
	alturaTotal  = 156 // do topo da cabeça até a gola

	// Em terminais pequenos, a câmera se aproxima do rosto, onde está a expressão.
	larguraRosto = 90
	alturaRosto  = 80
	topoRosto    = 33

	margemEsquerda = 24 // sobra espaço ao lado do rosto para o Zz, a gota etc.
)

// Escalas, em pontos do terminal por unidade do desenho.
const (
	escalaMinima = 0.5 // abaixo disso os olhos viram borrão
	escalaNitida = 0.8 // a partir daqui dá para mostrar a personagem inteira
	escalaMaxima = 1.6
)

// Desenhar devolve a personagem no maior tamanho que cabe no espaço, medido em
// caracteres, ou "" se o espaço for pequeno demais para ela ficar legível.
//
// Os segundos são o tempo da animação e movem o cabelo. Com piscando, os olhos
// abertos aparecem fechados por um instante.
func Desenhar(h Humor, piscando bool, segundos float64, colunas, linhas int) string {
	largura, altura := float64(colunas*braille.Largura), float64(linhas*braille.Altura) // em pontos

	escala := min(largura/larguraTotal, altura/alturaTotal, escalaMaxima)
	if escala < escalaNitida {
		escala = min(largura/larguraRosto, altura/alturaRosto, escalaNitida)
	}
	if escala < escalaMinima {
		return ""
	}

	c := camera{
		x:       margemEsquerda,
		largura: min(larguraTotal, largura/escala),
		altura:  min(alturaTotal, altura/escala),
	}
	// Se couber a altura toda, começa no topo da cabeça. Se não, desce até a franja.
	c.y = topoRosto * (alturaTotal - c.altura) / (alturaTotal - alturaRosto)

	t := novaTela(c, escala)
	v := vento{segundos}
	desenharPele(t)
	desenharRosto(t, h, piscando, segundos)
	desenharCabeloLongo(t, v)
	desenharFranja(t, v)
	t.limpar()
	return braille.Texto(t.pontos)
}
