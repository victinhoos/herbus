package requisicao

import "encoding/json"

// Dados são valores do usuário para as tags. Cada requisição usa a linha seguinte,
// voltando à primeira no fim.
type Dados []Linha

// Linha guarda os valores em JSON, pelo nome da tag, sem o arroba.
type Linha map[string]json.RawMessage
