// Package config guarda em um arquivo as escolhas feitas na tela Config, para elas
// valerem na próxima vez. As opções do teste de carga também virão para cá.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Config são as escolhas do usuário. O valor zero é o padrão do programa.
type Config struct {
	Tema        string `json:"tema"`
	FonteGrande bool   `json:"fonte_grande"`
}

// caminho fica na pasta de configurações do sistema, que no Linux é ~/.config.
func caminho() (string, error) {
	pasta, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(pasta, "herbus", "config.json"), nil
}

// Carregar lê as escolhas salvas. Na primeira vez ainda não existe arquivo: isso
// não é um erro, e o resultado é o padrão.
func Carregar() (Config, error) {
	arquivo, err := caminho()
	if err != nil {
		return Config{}, err
	}
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(dados, &c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", arquivo, err)
	}
	return c, nil
}

// Salvar grava as escolhas, criando a pasta se for preciso.
func Salvar(c Config) error {
	arquivo, err := caminho()
	if err != nil {
		return err
	}
	dados, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(arquivo), 0o755); err != nil {
		return err
	}
	return os.WriteFile(arquivo, append(dados, '\n'), 0o644)
}
