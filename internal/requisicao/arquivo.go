package requisicao

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"herbus/internal/config"
)

const nomeDoArquivo = "requisicoes.json"

// Carregar lê as requisições salvas. Se nunca houve um arquivo, a lista é nil.
func Carregar() ([]Requisicao, error) {
	arquivo, err := config.Caminho(nomeDoArquivo)
	if err != nil {
		return nil, err
	}
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lista []Requisicao
	if err := json.Unmarshal(dados, &lista); err != nil {
		return nil, fmt.Errorf("%s: %w", arquivo, err)
	}
	return lista, nil
}

// Salvar troca o arquivo pela lista nova. Só o usuário consegue lê-lo, porque os
// cabeçalhos podem ter senhas e tokens.
func Salvar(lista []Requisicao) error {
	arquivo, err := config.Caminho(nomeDoArquivo)
	if err != nil {
		return err
	}
	var dados bytes.Buffer
	e := json.NewEncoder(&dados)
	e.SetIndent("", "  ")
	e.SetEscapeHTML(false) // mantém o & das URLs legível
	if err := e.Encode(lista); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(arquivo), 0o755); err != nil {
		return err
	}
	// Escreve ao lado e depois renomeia: se algo falhar no meio, a lista antiga fica.
	provisorio := arquivo + ".novo"
	if err := os.WriteFile(provisorio, dados.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(provisorio, arquivo)
}
