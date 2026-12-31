package main

import (
	"fmt"
	"os"

	"herbus/internal/menu"
)

func main() {
	if err := menu.Executar(); err != nil {
		fmt.Fprintln(os.Stderr, "erro ao abrir o menu:", err)
		os.Exit(1)
	}
}
