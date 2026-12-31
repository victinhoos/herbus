package requisicao

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Item é uma pasta ou um arquivo.
type Item struct {
	Nome  string
	Pasta bool
}

// ListarPasta mostra só o que dá para importar: as pastas, primeiro, e os arquivos
// .json e .csv. O que começa com ponto fica de fora, por ser oculto.
func ListarPasta(pasta string) ([]Item, error) {
	return listar(pasta, func(nome string) bool { return strings.EqualFold(filepath.Ext(nome), ".json") || ehCSV(nome) })
}

// ListarArquivos mostra as pastas e todos os arquivos, para escolher um anexo.
func ListarArquivos(pasta string) ([]Item, error) {
	return listar(pasta, func(string) bool { return true })
}

func listar(pasta string, serve func(nome string) bool) ([]Item, error) {
	entradas, err := os.ReadDir(pasta)
	if err != nil {
		return nil, err
	}
	var itens []Item
	for _, e := range entradas {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		ehPasta := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 { // um atalho pode levar a uma pasta
			info, err := os.Stat(filepath.Join(pasta, e.Name()))
			ehPasta = err == nil && info.IsDir()
		}
		if ehPasta || serve(e.Name()) {
			itens = append(itens, Item{e.Name(), ehPasta})
		}
	}
	slices.SortStableFunc(itens, func(a, b Item) int {
		if a.Pasta != b.Pasta {
			if a.Pasta {
				return -1
			}
			return 1
		}
		return cmp.Compare(strings.ToLower(a.Nome), strings.ToLower(b.Nome))
	})
	return itens, nil
}
