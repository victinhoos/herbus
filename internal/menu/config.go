package menu

import (
	"strings"

	"herbus/internal/personagem"
)

// As opções da tela Config, na ordem em que aparecem.
const (
	opcaoCor = iota
	opcaoFonte
	totalOpcoes // sempre por último: conta quantas existem
)

func (m modelo) teclaNaConfig(tecla string) modelo {
	switch tecla {
	case "up", "k":
		m.opcao = (m.opcao - 1 + totalOpcoes) % totalOpcoes
	case "down", "j":
		m.opcao = (m.opcao + 1) % totalOpcoes
	case "right", "l", "enter":
		return m.trocarOpcao(1)
	case "left", "h":
		return m.trocarOpcao(-1)
	}
	return m
}

// trocarOpcao muda o valor da opção selecionada e já o salva. O efeito aparece na
// hora, porque a View desenha sempre com a configuração atual.
func (m modelo) trocarOpcao(passo int) modelo {
	switch m.opcao {
	case opcaoCor:
		i := indiceDoTema(m.cfg.Tema) + passo
		m.cfg.Tema = temas[(i+len(temas))%len(temas)].nome
	case opcaoFonte:
		m.cfg.FonteGrande = !m.cfg.FonteGrande
	}
	m.erroAoSalvar = m.salvar(m.cfg)
	return m
}

// listaDeOpcoes mostra o nome de cada opção e, embaixo, o valor dela. As setas em
// volta do valor indicam a opção selecionada.
func (m modelo) listaDeOpcoes(t tema) string {
	tamanho := "Normal"
	if m.cfg.FonteGrande {
		tamanho = "Grande"
	}
	opcoes := [totalOpcoes]struct{ nome, valor string }{
		opcaoCor:   {"Cor", t.nome},
		opcaoFonte: {"Tamanho da fonte", tamanho},
	}
	var linhas []string
	for i, o := range opcoes {
		valor := m.escrever("  " + o.valor)
		if i == m.opcao {
			valor = t.destacar(m.escrever("< " + o.valor + " >"))
		}
		linhas = append(linhas, t.apagar(o.nome), valor)
	}
	return strings.Join(linhas, "\n")
}

// reacaoNaConfig faz a personagem comentar a opção selecionada.
func (m modelo) reacaoNaConfig() (personagem.Humor, string) {
	switch {
	case m.erroAoSalvar != nil:
		return personagem.Preocupada, "Não consegui salvar isso..."
	case m.opcao == opcaoCor:
		return personagem.Feliz, temas[indiceDoTema(m.cfg.Tema)].fala
	case !m.cfg.FonteGrande:
		return personagem.Neutra, "Quer letras maiores?"
	case !m.fonteGrande():
		return personagem.Preocupada, "Não cabe! Aumente a janela."
	default:
		return personagem.Feliz, "Agora dá para ler de longe!"
	}
}
