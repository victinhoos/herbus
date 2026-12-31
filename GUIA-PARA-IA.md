# Herbus: guia para uma IA criar o arquivo de requisições

**Para quem usa o Herbus:** anexe este arquivo em uma conversa com uma IA (ChatGPT, Claude, Gemini...) e mande junto:

1. a mensagem abaixo, com a sua API no lugar dos colchetes;
2. o que descreve a API: as rotas do código, o Swagger/OpenAPI, uma coleção do Postman ou comandos `curl`.

> Leia o guia e crie o arquivo .json do Herbus para a minha API. O endereço dela é [http://localhost:3000]. Quero testar [listar produtos e cadastrar usuário].

Salve a resposta como `minha-api.json` na pasta `exemplos` do Herbus. No programa, abra **Play → Importar** e escolha o arquivo.

Não mande senhas nem tokens de verdade para a IA. Preencha isso depois, no arquivo ou no Herbus.

---

**Daqui para baixo, as instruções são para a IA.**

## O que é o Herbus

O Herbus é um programa de terminal que faz teste de carga em APIs HTTP. A cada segundo, ele dispara várias cópias de uma requisição ao mesmo tempo, mede cada resposta e salva tudo em um CSV.

O seu trabalho é escrever o arquivo `.json` com as requisições. A quantidade por segundo e a duração **não** vão no arquivo: a pessoa escolhe na tela.

## O que entregar

1. Um arquivo `.json` no formato abaixo, em um bloco de código, completo e pronto para salvar.
2. Um arquivo `.csv`, **só se** o teste precisar de valores específicos (veja "Dados em um .csv").
3. Depois dos arquivos, uma lista curta do que a pessoa precisa preencher ou conferir.

Não invente rotas, campos nem endereços. Se faltar uma informação essencial, como o endereço da API, pergunte antes.

## Formato

```json
{
  "requisicoes": [
    {
      "nome": "Listar produtos",
      "metodo": "GET",
      "url": "http://localhost:3000/produtos?pagina=1"
    },
    {
      "nome": "Cadastrar usuário",
      "metodo": "POST",
      "url": "http://localhost:3000/usuarios",
      "cabecalhos": {"Authorization": "Bearer COLE_SEU_TOKEN_AQUI"},
      "corpo": {"nome": "@nome", "email": "@email", "idade": "@numero"}
    }
  ]
}
```

| Campo | Obrigatório | Regra |
|---|---|---|
| `nome` | sim | Texto curto, de até uns 20 caracteres, diferente em cada requisição. |
| `metodo` | não | `GET`, `POST`, `PUT`, `PATCH`, `DELETE` ou `HEAD`. Sem ele, vale `GET`. Escreva sempre. |
| `url` | sim | Completa, começando com `http://` ou `https://`. |
| `cabecalhos` | não | Objeto em que **todos os valores são textos**: `"X-Versao": "2"`, e não `2`. |
| `corpo` | não | O JSON a enviar, escrito direto, e **não** como um texto com aspas escapadas. |
| `arquivos` | não | Arquivos a enviar, como `{"campo": "arquivo.pdf"}`. Veja "Enviar PDF, foto e outros arquivos". |
| `tags` | não | Nome do `.csv` ou `.json` com os dados. No começo do arquivo, vale para todas as requisições; dentro de uma, só para ela. |

- Os nomes dos campos são em português, sem acento e em minúsculas.
- O arquivo é JSON puro: sem comentários e sem vírgula depois do último item.
- Quando há `corpo`, o Herbus já envia `Content-Type: application/json`.
- O corpo é sempre escrito em JSON. Formulários `application/x-www-form-urlencoded`, XML e texto puro não funcionam: avise a pessoa e deixe essas rotas de fora.
- Variáveis de outros programas, como `{{baseUrl}}` do Postman ou `:id` de rotas, não existem aqui. Troque pelo valor real ou por uma tag.

## Tags: um valor novo em cada requisição

| Tag | Vira |
|---|---|
| `@email` | e-mail sorteado, como `k3x9a2m7qp@example.com` |
| `@nome` | um primeiro nome, como `Ana` |
| `@numero` | número sorteado de 1 a 1000 |
| `@id` | a ordem da requisição: 1, 2, 3... |
| `@uuid` | um UUID |
| `@aleatorio` | 10 letras e números |

- Funcionam no `corpo`, nos valores dos `cabecalhos` e na `url` depois do servidor. Não funcionam no servidor nem na porta.
- No `corpo`, a tag fica **sempre entre aspas**. Se `@numero` ou `@id` ocupar o valor inteiro, o Herbus tira as aspas: `"idade": "@numero"` é enviado como `"idade": 42`.
- Dá para misturar com texto: `"Pedido @id"`. Evite letra, número, ponto ou hífen logo antes do `@`, porque ali ele é lido como parte de um e-mail: use `pedido_@id`, e não `pedido-@id`.
- A mesma tag repetida em uma requisição tem o mesmo valor. É útil para confirmar o e-mail.
- Uma tag que não existe é enviada como está escrita. Use só as desta tabela ou os nomes das colunas dos dados.
- Para cadastros, use `@email`: o domínio `example.com` é reservado para testes, e o endereço nunca é de alguém.

## Dados em um .csv

Use quando os valores precisam existir na API, como logins já cadastrados ou códigos de produtos. Cada coluna vira uma tag, e cada requisição usa a linha seguinte, voltando à primeira no fim.

`logins.csv`

```csv
usuario,senha,loja:numero
ana,SENHA_DE_TESTE_1,1
bruno,SENHA_DE_TESTE_2,2
```

`login.json`

```json
{
  "tags": "logins.csv",
  "requisicoes": [
    {
      "nome": "Entrar",
      "metodo": "POST",
      "url": "http://localhost:3000/login",
      "corpo": {"usuario": "@usuario", "senha": "@senha", "loja": "@loja"}
    }
  ]
}
```

- A primeira linha tem os nomes das colunas, com letras, números e `_`, sem `@`.
- Os valores são enviados como texto. Para enviar como número, o título termina com `:numero`, mas a tag fica sem isso: a coluna `loja:numero` é a tag `@loja`.
- Escreva só o nome do arquivo em `tags`, sem pasta. Os dois arquivos ficam na mesma pasta.
- O `.csv` precisa existir na hora de importar. Se você usar `tags`, entregue o arquivo também.
- Se uma coluna tiver o nome de uma tag pronta, como `email`, vale a do arquivo.

## Enviar PDF, foto e outros arquivos

Use quando a rota recebe `multipart/form-data`. Com `arquivos`, o Herbus envia um formulário, e cada item do `corpo` vira um campo de texto dele.

`curriculos.json`

```json
{
  "requisicoes": [
    {
      "nome": "Enviar currículo",
      "metodo": "POST",
      "url": "http://localhost:3000/curriculos",
      "corpo": {"nome": "@nome", "email": "@email"},
      "arquivos": {"curriculo": "curriculo.pdf"}
    }
  ]
}
```

- À esquerda fica o **nome do campo** que a API espera; à direita, o nome do arquivo.
- Escreva só o nome do arquivo, sem pasta. Ele fica na mesma pasta do `.json`.
- Você não consegue criar o PDF ou a foto: diga à pessoa qual arquivo colocar na pasta **antes** de importar, com o nome exato.
- Só vale com `POST`, `PUT` ou `PATCH`, e cada arquivo pode ter até 20 MB.
- Não escreva o cabeçalho `Content-Type`: o Herbus põe o certo.
- As tags funcionam no `corpo`, mas não no nome do arquivo: todas as requisições enviam o mesmo.

## Cuidados

- **Só APIs da própria pessoa** ou que ela tenha autorização para testar. Prefira `localhost` ou um ambiente de testes, e não produção.
- **Senhas e tokens:** nunca invente um que pareça real. Use um aviso como `COLE_SEU_TOKEN_AQUI` e diga onde preencher.
- **`POST`, `PUT`, `PATCH` e `DELETE` mudam dados de verdade**, centenas de vezes por segundo. Avise a pessoa, e só inclua `DELETE` se ela pedir.
- As requisições não conversam entre si: uma não consegue usar a resposta da outra. Se uma rota precisa de um token de login, a pessoa tem de gerar o token antes.

## Confira antes de responder

- [ ] O JSON é válido, sem comentários.
- [ ] Toda requisição tem `nome`, `metodo` e `url`, e nenhum nome se repete.
- [ ] As URLs são completas, sem `{{variavel}}` nem `:id`.
- [ ] O `corpo` é um objeto, e não um texto.
- [ ] Toda tag está na tabela ou é uma coluna do `.csv` entregue.
