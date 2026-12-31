package config

import (
	"os"
	"path/filepath"
	"testing"
)

// pastaTemporaria evita que os testes mexam na configuração de verdade. Cada
// sistema usa uma variável: Linux, macOS e Windows.
func pastaTemporaria(t *testing.T) {
	pasta := t.TempDir()
	for _, variavel := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		t.Setenv(variavel, pasta)
	}
}

func TestSalvarECarregar(t *testing.T) {
	pastaTemporaria(t)
	if c, err := Carregar(); err != nil || c != (Config{}) {
		t.Errorf("na primeira vez: %+v, %v; quer o padrão, sem erro", c, err)
	}
	quer := Config{Tema: "Matrix", FonteGrande: true}
	if err := Salvar(quer); err != nil {
		t.Fatal(err)
	}
	if c, err := Carregar(); err != nil || c != quer {
		t.Errorf("carregou %+v, %v; quer %+v", c, err, quer)
	}
}

func TestArquivoEstragado(t *testing.T) {
	pastaTemporaria(t)
	arquivo, err := Caminho(nomeDoArquivo)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(arquivo), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arquivo, []byte(`{"tema": "Matrix", `), 0o644); err != nil {
		t.Fatal(err)
	}
	if c, err := Carregar(); err == nil || c != (Config{}) {
		t.Errorf("carregou %+v, %v; quer o padrão e um erro", c, err)
	}
}
