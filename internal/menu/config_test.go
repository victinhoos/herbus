package menu

import (
	"errors"
	"testing"

	"herbus/internal/config"
	"herbus/internal/personagem"
)

// naConfig abre a tela Config. Em vez de gravar em disco, salvar só anota o que
// recebeu e devolve o erro pedido.
func naConfig(erro error) (modelo, *config.Config) {
	var salvo config.Config
	m := modelo{salvar: func(c config.Config) error {
		salvo = c
		return erro
	}}
	m, _ = enviar(m, baixo, baixo, enter)
	return m, &salvo
}

func TestTrocarACor(t *testing.T) {
	m, salvo := naConfig(nil)
	m, _ = enviar(m, direita)
	if salvo.Tema != "Matrix" {
		t.Errorf("depois de →: salvou %q, quer Matrix", salvo.Tema)
	}
	enviar(m, esquerda, esquerda) // passa pelo primeiro e dá a volta
	if ultimo := temas[len(temas)-1].nome; salvo.Tema != ultimo {
		t.Errorf("dando a volta: salvou %q, quer %q", salvo.Tema, ultimo)
	}
}

func TestTrocarAFonte(t *testing.T) {
	m, salvo := naConfig(nil)
	m, _ = enviar(m, baixo, direita)
	if !salvo.FonteGrande {
		t.Error("→ deveria salvar a fonte grande")
	}
	enviar(m, direita)
	if salvo.FonteGrande {
		t.Error("→ de novo deveria voltar à fonte normal")
	}
}

func TestFalhaAoSalvar(t *testing.T) {
	m, _ := naConfig(errors.New("disco cheio"))
	m, _ = enviar(m, direita)
	if h, _ := m.reacao(); h != personagem.Preocupada {
		t.Errorf("reação = %v, quer Preocupada", h)
	}
	if m.cfg.Tema != "Matrix" {
		t.Error("mesmo sem salvar, a cor deveria mudar até o programa fechar")
	}
}

func TestTemaDesconhecidoUsaOPadrao(t *testing.T) {
	if i := indiceDoTema("Roxo"); i != 0 {
		t.Errorf("índice = %d, quer 0", i)
	}
}
