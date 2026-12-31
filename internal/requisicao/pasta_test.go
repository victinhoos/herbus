package requisicao

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestListarPasta(t *testing.T) {
	raiz := t.TempDir()
	for _, p := range []string{"zebra", "Documentos", ".oculta"} {
		os.Mkdir(filepath.Join(raiz, p), 0o755)
	}
	for _, a := range []string{"b.json", "A.JSON", "c.csv", "foto.png", ".oculto.json"} {
		os.WriteFile(filepath.Join(raiz, a), nil, 0o600)
	}
	quer := []Item{{"Documentos", true}, {"zebra", true}, {"A.JSON", false}, {"b.json", false}, {"c.csv", false}}
	if veio, err := ListarPasta(raiz); err != nil || !reflect.DeepEqual(veio, quer) {
		t.Errorf("veio %v (%v), quer %v", veio, err, quer)
	}
	if _, err := ListarPasta(filepath.Join(raiz, "nao-existe")); err == nil {
		t.Error("uma pasta que não existe deveria dar erro")
	}
}
