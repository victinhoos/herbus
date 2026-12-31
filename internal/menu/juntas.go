package menu

import (
	"fmt"
	"slices"
	"strings"

	"herbus/internal/carga"
	"herbus/internal/personagem"
	"herbus/internal/requisicao"
)

const partesVisiveis = 3 // requisições na tela do teste

// marcar põe ou tira a requisição do cursor das que serão testadas juntas. As marcas
// guardam o nome, que é único e continua valendo se a lista mudar.
func (m modelo) marcar() modelo {
	if m.linha != linhaCartoes {
		return m.comentar(personagem.Preocupada, "Escolha um cartão primeiro.")
	}
	nome := m.lista[m.escolhida].Nome
	// Sempre em uma lista nova, porque a transição ainda desenha a antiga.
	novas := slices.DeleteFunc(slices.Clone(m.marcadas), func(n string) bool { return n == nome })
	if len(novas) == len(m.marcadas) {
		novas = append(novas, nome)
	}
	m.marcadas = novas
	return m
}

// marcarAndando marca a do cursor e a vizinha, como quem seleciona arrastando.
func (m modelo) marcarAndando(passo int) modelo {
	if m.linha != linhaCartoes {
		return m.marcar()
	}
	if !m.marcada(m.lista[m.escolhida]) {
		m = m.marcar()
	}
	m.escolhida = (m.escolhida + passo + len(m.lista)) % len(m.lista)
	if !m.marcada(m.lista[m.escolhida]) {
		m = m.marcar()
	}
	return m
}

func (m modelo) marcada(r requisicao.Requisicao) bool { return slices.Contains(m.marcadas, r.Nome) }

// alvos são as marcadas, na ordem da lista. Com menos de duas, é só a do cursor.
func (m modelo) alvos() []requisicao.Requisicao {
	var juntas []requisicao.Requisicao
	for _, r := range m.lista {
		if m.marcada(r) {
			juntas = append(juntas, r)
		}
	}
	if len(juntas) < 2 {
		return m.lista[m.escolhida : m.escolhida+1]
	}
	return juntas
}

func (m modelo) emGrupo() bool { return len(m.lista) > 0 && len(m.alvos()) > 1 }

// tituloDosDetalhes é o nome da requisição ou quantas são.
func (m modelo) tituloDosDetalhes() string {
	alvos := m.alvos()
	if len(alvos) > 1 {
		return m.escreverNome(fmt.Sprintf("%d juntas", len(alvos)), cortar)
	}
	return m.escreverNome(alvos[0].Nome, cortar)
}

// enderecos é o que será chamado: "GET http://..." ou "GET Buscar + POST Cadastrar".
func (m modelo) enderecos() string {
	alvos := m.alvos()
	if len(alvos) == 1 {
		return alvos[0].Metodo + " " + alvos[0].URL
	}
	var nomes []string
	for _, r := range alvos {
		nomes = append(nomes, r.Metodo+" "+r.Nome)
	}
	return strings.Join(nomes, " + ")
}

// verPartes mostra como foi cada requisição. Se não couberem todas, ficam as piores.
func verPartes(partes []carga.Parte, largura int) []string {
	sobram := 0
	if len(partes) > partesVisiveis {
		partes = slices.Clone(partes)
		slices.SortStableFunc(partes, func(a, b carga.Parte) int {
			if d := b.PorcentoDeErros() - a.PorcentoDeErros(); d != 0 {
				return d
			}
			return int(b.Media - a.Media)
		})
		sobram = len(partes) - (partesVisiveis - 1)
		partes = partes[:partesVisiveis-1]
	}
	var linhas []string
	for _, p := range partes {
		numeros := fmt.Sprintf(" · erros %d%% · %s", p.PorcentoDeErros(), emTempo(p.Media))
		linhas = append(linhas, cortar(p.Metodo+" "+p.Nome, largura-len([]rune(numeros)))+numeros)
	}
	if sobram > 0 {
		linhas = append(linhas, fmt.Sprintf("e mais %d, melhores", sobram))
	}
	return linhas
}
