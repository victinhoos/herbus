package main

import (
	"fmt"
	"os"

	"herbus/internal/config"
	"herbus/internal/menu"
	"herbus/internal/requisicao"
)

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
	err = menu.Executar(menu.Dados{
		Config:            cfg,
		SalvarConfig:      config.Salvar,
		Requisicoes:       lista,
		SalvarRequisicoes: requisicao.Salvar,
	})
	if err != nil {
		sair(err)
	}
}

func sair(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
