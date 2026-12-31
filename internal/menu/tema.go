package menu

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// tema são as cores da tela. Uma cor vazia usa a do próprio terminal.
type tema struct {
	nome     string
	destaque lipgloss.Color // título, item selecionado, borda e personagem
	texto    lipgloss.Color
	apagada  lipgloss.Color // ajuda e nomes das opções
	fundo    lipgloss.Color
	fala     string // o que a personagem diz quando o tema é escolhido
}

// temas aparecem em Config nesta ordem, e o primeiro é o padrão. Para criar outro,
// basta acrescentar uma linha.
var temas = []tema{
	{"Rosa", "212", "", "245", "", "Essa cor combina comigo!"},
	{"Matrix", "#00FF41", "#00CC33", "#008F11", "#000000", "Siga o coelho branco..."},
	{"Azul", "#4DD2FF", "#3BB0DB", "#2C82A6", "#000000", "Calmo como o mar."},
	{"Ouro", "#FFB000", "#DB9700", "#A37000", "#000000", "Lembra um monitor antigo."},
	{"Branco", "#FFFFFF", "#C8C8C8", "#8A8A8A", "#000000", "Preto no branco, clássico."},
}

// indiceDoTema procura pelo nome. Um nome que não existe, como o de um arquivo de
// configuração editado à mão, vale como o padrão.
func indiceDoTema(nome string) int {
	return max(0, slices.IndexFunc(temas, func(t tema) bool { return t.nome == nome }))
}

func (t tema) destacar(texto string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(t.destaque).Render(texto)
}

func (t tema) apagar(texto string) string {
	return lipgloss.NewStyle().Foreground(t.apagada).Render(texto)
}

const zerar = "\x1b[0m" // código que faz o terminal voltar às cores dele

// pintar aplica as cores de texto e de fundo do tema à janela inteira.
//
// Todo trecho colorido termina com o código zerar, que desliga também o fundo. Por
// isso as cores do tema são ligadas de novo depois de cada um.
func (t tema) pintar(saida string, largura, altura int) string {
	cores := lipgloss.NewStyle().Foreground(t.texto).Background(t.fundo)
	ligar, _, _ := strings.Cut(cores.Render("x"), "x")
	if ligar == "" { // o tema usa as cores do terminal, ou o terminal não tem cores
		return saida
	}
	linhas := strings.Split(saida, "\n")
	for len(linhas) < altura {
		linhas = append(linhas, "")
	}
	for i, l := range linhas {
		resto := strings.Repeat(" ", max(0, largura-lipgloss.Width(l)))
		linhas[i] = ligar + strings.ReplaceAll(l, zerar, zerar+ligar) + resto + zerar
	}
	return strings.Join(linhas, "\n")
}
