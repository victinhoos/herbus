package requisicao

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Tag é trocada por um valor novo em cada requisição.
type Tag struct {
	Nome      string // com o arroba
	Descricao string
	criar     func(numero int) string
	eNumero   bool
}

// Tags são as que funcionam sem nenhum arquivo.
var Tags = []Tag{
	{Nome: "@aleatorio", Descricao: "letras e números", criar: func(int) string { return aleatorio() }},
	// O example.com é reservado para testes: o e-mail nunca é de alguém.
	{Nome: "@email", Descricao: "e-mail sorteado", criar: func(int) string { return aleatorio() + "@example.com" }},
	{Nome: "@nome", Descricao: "Ana, Bruno...", criar: func(int) string { return nomes[rand.IntN(len(nomes))] }},
	{Nome: "@numero", Descricao: "de 1 a 1000", criar: func(int) string { return strconv.Itoa(1 + rand.IntN(1000)) }, eNumero: true},
	{Nome: "@id", Descricao: "ordem: 1, 2, 3...", criar: strconv.Itoa, eNumero: true},
	{Nome: "@uuid", Descricao: "identificador", criar: func(int) string { return uuid() }},
}

var nomes = []string{"Ana", "Bruno", "Carla", "Diego", "Elisa", "Felipe", "Gabriela", "Hugo", "Isabela", "Lucas", "Marina", "Rafael"}

var padraoDeTag = regexp.MustCompile(`@[\p{L}_][\p{L}\p{N}_]*`)

// Preencher devolve a requisição com as tags trocadas e a lista do que foi usado, como
// "@id=7 @nome=Ana". Uma tag repetida tem o mesmo valor em toda a requisição, para
// servir em campos como e-mail e confirmação de e-mail.
//
// Dos dados do usuário, a lista só diz a linha, porque eles podem ter senhas. Se um
// campo deles tiver o nome de uma tag pronta, vale o dele.
func (r Requisicao) Preencher(numero int, dados Dados) (Requisicao, string) {
	p := preenchimento{numero: numero, valores: map[string]valor{}}
	if len(dados) > 0 {
		i := (numero - 1) % len(dados)
		p.linha = dados[i]
		p.usados = append(p.usados, "linha="+strconv.Itoa(i+1))
	}
	// O servidor nunca muda: ele já foi conferido e, se preciso, confirmado.
	servidor, resto := separarServidor(r.URL)
	caminho, busca, temBusca := strings.Cut(resto, "?")
	r.URL = servidor + p.trocar(caminho, naURL(url.PathEscape))
	if temBusca {
		r.URL += "?" + p.trocar(busca, naURL(url.QueryEscape))
	}
	cabecalhos := make(map[string]string, len(r.Cabecalhos))
	for nome, texto := range r.Cabecalhos {
		cabecalhos[nome] = p.trocar(texto, noCabecalho)
	}
	r.Cabecalhos = cabecalhos
	r.Corpo = []byte(p.trocar(string(r.Corpo), noCorpo))
	return r, strings.Join(p.usados, " ")
}

func separarServidor(url string) (servidor, resto string) {
	_, depois, _ := strings.Cut(url, "://")
	if i := strings.IndexAny(depois, "/?#"); i >= 0 {
		corte := len(url) - len(depois) + i
		return url[:corte], url[corte:]
	}
	return url, ""
}

// valor é o que entra no lugar de uma tag.
type valor struct {
	texto string
	cru   string // como o JSON escreve um número, true, null ou objeto; "" para textos
}

type preenchimento struct {
	numero  int
	linha   Linha
	valores map[string]valor
	usados  []string
}

// escrita diz como um valor aparece em cada lugar. Ela recebe a posição da tag e
// devolve a que será trocada, porque no corpo as aspas às vezes saem junto.
type escrita func(v valor, texto string, de, ate int) (novo string, novoDe, novoAte int)

func naURL(escapar func(string) string) escrita {
	return func(v valor, _ string, de, ate int) (string, int, int) { return escapar(v.texto), de, ate }
}

// noCabecalho troca as quebras de linha, que criariam outro cabeçalho.
func noCabecalho(v valor, _ string, de, ate int) (string, int, int) {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(v.texto), de, ate
}

// noCorpo mantém o JSON válido. Uma tag sozinha entre aspas perde as aspas se o valor
// não for texto: "idade": "@numero" vira "idade": 42.
func noCorpo(v valor, texto string, de, ate int) (string, int, int) {
	if v.cru != "" && sozinhaNoValor(texto, de, ate) {
		return v.cru, de - 1, ate + 1
	}
	return dentroDeAspas(v.texto), de, ate
}

func (p *preenchimento) trocar(texto string, escrever escrita) string {
	var s strings.Builder
	copiado := 0
	for _, achada := range padraoDeTag.FindAllStringIndex(texto, -1) {
		de, ate := achada[0], achada[1]
		// Em ana@email.com o arroba é do endereço, porque vem logo depois de uma letra.
		if de > 0 && fazParteDeEndereco(texto[de-1]) {
			continue
		}
		v, existe := p.valor(texto[de:ate])
		if !existe {
			continue
		}
		novo, de, ate := escrever(v, texto, de, ate)
		s.WriteString(texto[copiado:de])
		s.WriteString(novo)
		copiado = ate
	}
	s.WriteString(texto[copiado:])
	return s.String()
}

func (p *preenchimento) valor(tag string) (valor, bool) {
	if v, usado := p.valores[tag]; usado {
		return v, true
	}
	if cru, existe := p.linha[tag[1:]]; existe {
		v := lerValor(cru)
		p.valores[tag] = v
		return v, true
	}
	for _, t := range Tags {
		if t.Nome == tag {
			v := valor{texto: t.criar(p.numero)}
			if t.eNumero {
				v.cru = v.texto
			}
			p.valores[tag] = v
			p.usados = append(p.usados, tag+"="+v.texto)
			return v, true
		}
	}
	return valor{}, false
}

func lerValor(cru json.RawMessage) valor {
	var texto string
	switch {
	case string(cru) == "null":
		return valor{cru: "null"}
	case json.Unmarshal(cru, &texto) == nil:
		return valor{texto: texto}
	}
	var compacto bytes.Buffer
	json.Compact(&compacto, cru) // já foi conferido na leitura
	return valor{texto: compacto.String(), cru: compacto.String()}
}

func dentroDeAspas(texto string) string {
	var s bytes.Buffer
	e := json.NewEncoder(&s)
	e.SetEscapeHTML(false)
	e.Encode(texto) // um texto sempre dá certo
	return strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(s.String()), `"`), `"`)
}

// sozinhaNoValor diz se a tag ocupa um valor inteiro do JSON, e não uma chave.
func sozinhaNoValor(texto string, de, ate int) bool {
	return de > 0 && texto[de-1] == '"' && (de < 2 || texto[de-2] != '\\') && ate < len(texto) && texto[ate] == '"' &&
		!strings.HasPrefix(strings.TrimSpace(texto[ate+1:]), ":")
}

func fazParteDeEndereco(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c >= 0x80 || c == '.' || c == '-'
}

func aleatorio() string {
	const letras, todos = "abcdefghijklmnopqrstuvwxyz", "abcdefghijklmnopqrstuvwxyz0123456789"
	s := []byte{letras[rand.IntN(len(letras))]}
	for range 9 {
		s = append(s, todos[rand.IntN(len(todos))])
	}
	return string(s)
}

// uuid é da versão 4, a que é toda sorteada. Serve para testes, não para segurança.
func uuid() string {
	a, b := rand.Uint64(), rand.Uint64()
	return fmt.Sprintf("%08x-%04x-4%03x-%04x-%012x", a>>32, a>>16&0xffff, a&0xfff, b>>48&0x3fff|0x8000, b&0xffffffffffff)
}
