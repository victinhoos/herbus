package main

import (
	"fmt"
	"os"
	"path/filepath"

	"herbus/internal/carga"
	"herbus/internal/config"
	"herbus/internal/exemplo"
	"herbus/internal/menu"
	"herbus/internal/requisicao"
)

// pastaDosResultados fica dentro da pasta em que o programa foi aberto.
const pastaDosResultados = "resultados"

func main() {
	cfg, err := config.Carregar()
	if err != nil {
		// Por enquanto só a aparência depende dela, então avisa e segue com o padrão.
		fmt.Fprintln(os.Stderr, "aviso: configuração ignorada:", err)
	}
	lista, err := requisicao.Carregar()
	if err != nil {
		// Aqui não dá para seguir: a próxima requisição salva apagaria as outras.
		sair(fmt.Errorf("ler as requisições: %w", err))
	}
	if lista == nil { // nunca salvou nada; quem apagou todas tem uma lista vazia
		lista = exemplo.Requisicoes()
	}
	exemplo.Limpar(lista)
	if err := exemplo.Iniciar(); err != nil {
		// Acontece se a porta estiver em uso, por exemplo por outro Herbus aberto.
		fmt.Fprintln(os.Stderr, "aviso: a API Hello World não abriu:", err)
	}
	err = menu.Executar(menu.Dados{
		Config:            cfg,
		SalvarConfig:      config.Salvar,
		Requisicoes:       lista,
		SalvarRequisicoes: requisicao.Salvar,
		EhExemplo:         exemplo.EhExemplo,
		LerDados:          requisicao.LerDados,
		LerRequisicoes:    requisicao.LerRequisicoes,
		LerAnexos:         requisicao.LerAnexos,
		ListarPasta:       requisicao.ListarPasta,
		ListarArquivos:    requisicao.ListarArquivos,
		PastaInicial:      pastaInicial(),
		IniciarTeste: func(p carga.Plano) (menu.Teste, error) {
			return carga.Iniciar(p, pastaDosResultados)
		},
		ListarTestes: func() ([]carga.Registro, error) { return carga.ListarTestes(pastaDosResultados) },
		LerTeste:     carga.LerTeste,
	})
	if err != nil {
		sair(err)
	}
}

// pastaInicial é a do usuário. Se ela não existir, como no Docker, usa a atual.
func pastaInicial() string {
	if pasta, err := os.UserHomeDir(); err == nil {
		if _, err := os.Stat(pasta); err == nil {
			return pasta
		}
	}
	pasta, err := os.Getwd()
	if err != nil {
		return string(filepath.Separator)
	}
	return pasta
}

func sair(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
