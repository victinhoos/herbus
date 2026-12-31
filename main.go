package main

import (
	"fmt"
	"os"

	"herbus/internal/config"
	"herbus/internal/menu"
)

func main() {
	cfg, err := config.Carregar()
	if err != nil {
		// Por enquanto só a aparência depende dela, então avisa e segue com o padrão.
		fmt.Fprintln(os.Stderr, "aviso: configuração ignorada:", err)
	}
	if err := menu.Executar(cfg, config.Salvar); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
