package menu

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// logo é o nome do programa em arte ASCII, com um texto para cada linha. Os blocos
// cheios são as letras, e as linhas duplas são a sombra delas.
type logo []string

var logoGrande = logo{
	"██╗  ██╗███████╗██████╗ ██████╗ ██╗   ██╗███████╗",
	"██║  ██║██╔════╝██╔══██╗██╔══██╗██║   ██║██╔════╝",
	"███████║█████╗  ██████╔╝██████╔╝██║   ██║███████╗",
	"██╔══██║██╔══╝  ██╔══██╗██╔══██╗██║   ██║╚════██║",
	"██║  ██║███████╗██║  ██║██████╔╝╚██████╔╝███████║",
	"╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═════╝  ╚═════╝ ╚══════╝",
}

var logoPequeno = logo{
	"█ █ █▀▀ █▀█ █▀▄ █ █ █▀▀",
	"█▀█ █▀▀ █▀▄ █▀▄ █ █ ▀▀█",
	"▀ ▀ ▀▀▀ ▀ ▀ ▀▀  ▀▀▀ ▀▀▀",
}

const (
	folgaDoLogo = 2 // colunas vazias de cada lado do logo

	// O logo pode passar na frente da ponta do cabelo, mas não do rosto nem da gola,
	// que ocupam as primeiras colunas da arte.
	colunasDoRosto = 42
)

func (l logo) largura() int { return lipgloss.Width(l[0]) }

// logoAoLado escolhe o maior logo que cabe à direita do rosto, em uma arte com a
// largura dada. Devolve nil se nenhum couber.
func logoAoLado(largura int) logo {
	for _, l := range []logo{logoGrande, logoPequeno} {
		if largura >= colunasDoRosto+l.largura()+2*folgaDoLogo {
			return l
		}
	}
	return nil
}

// pintarLogo usa a cor de destaque nas letras e a cor apagada na sombra.
func (t tema) pintarLogo(l logo) logo {
	pintado := make(logo, len(l))
	for y, linha := range l {
		var letras []int
		for x, r := range []rune(linha) {
			if strings.ContainsRune("█▀▄", r) {
				letras = append(letras, x)
			}
		}
		pintado[y] = lipgloss.StyleRunes(linha, letras,
			lipgloss.NewStyle().Foreground(t.destaque),
			lipgloss.NewStyle().Foreground(t.apagada))
	}
	return pintado
}

// pintarArte colore a arte e põe o logo no canto de baixo à direita. Como no título
// de um pôster, o cabelo passa por trás dele.
func (t tema) pintarArte(arte string, l logo) string {
	cor := lipgloss.NewStyle().Foreground(t.destaque)
	folga := strings.Repeat(" ", folgaDoLogo)
	pintado := t.pintarLogo(l)

	linhas := strings.Split(arte, "\n")
	topo := len(linhas) - len(l) - 1 // deixa uma linha vazia embaixo
	for y, linha := range linhas {
		depois := ""
		if i := y - topo; i >= 0 && i < len(l) {
			pontos := []rune(linha)
			linha = string(pontos[:len(pontos)-l.largura()-2*folgaDoLogo])
			depois = folga + pintado[i] + folga
		}
		linhas[y] = cor.Render(linha) + depois
	}
	return strings.Join(linhas, "\n")
}
