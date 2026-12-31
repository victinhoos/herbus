# Como o Herbus funciona

Este documento explica cada parte do projeto e por que ela é assim. Para aprender a usar, comece pelo [README](../README.md).

## A ideia geral

```text
main.go ── liga as partes
  ├── internal/menu          telas, teclas e desenho
  │     ├── personagem       o rosto e as expressões
  │     ├── letreiro         as letras grandes
  │     └── braille          transforma pontos em caracteres
  ├── internal/carga         dispara, mede e salva os testes
  ├── internal/requisicao    o que é uma requisição, tags e arquivos
  ├── internal/config        cor e fonte escolhidas
  └── internal/exemplo       a API Hello World
```

A regra mais importante é a direção: **o menu conhece o motor, mas o motor não conhece o menu**. O pacote `carga` não sabe que existe uma tela. Por isso dá para testá-lo sozinho e, um dia, usá-lo em outra interface.

É uma arquitetura hexagonal leve. O menu recebe funções prontas em `menu.Dados`, como `SalvarConfig` e `IniciarTeste`, e quem decide onde as coisas ficam é o `main.go`. Nos testes, essas funções são trocadas por versões de mentira, sem disco nem rede.

## O motor: `internal/carga`

| Arquivo | O que faz |
|---|---|
| `plano.go` | o que foi pedido e os limites |
| `teste.go` | o disparo e a contagem |
| `chamada.go` | uma requisição HTTP, do envio ao fim da resposta |
| `envio.go` | o corpo, em JSON ou com arquivos |
| `csv.go` | a gravação do resultado |
| `saude.go` | decide se a API está bem ou com gargalo |
| `historico.go` | lê os testes salvos e calcula p95 e p99 |

### Como o disparo funciona

A cada segundo sai uma **rodada**. Cada requisição roda em uma goroutine, e todas da rodada saem juntas.

**Por que uma rodada não espera a anterior?** Se esperasse, uma API lenta diminuiria a própria carga, e o teste mostraria um resultado melhor do que o real.

**Por que há um limite de 2.000 esperando resposta?** Uma API travada acumularia conexões até acabar a memória. Um canal com 2.000 vagas controla isso: cada requisição ocupa uma e a devolve no fim. Sem vaga, a próxima espera, e essa espera conta como fila.

**Quem escreve no CSV?** Uma goroutine só. As outras mandam o resultado por um canal, então duas nunca escrevem ao mesmo tempo.

**Para que serve o `Mutex`?** A goroutine que conta muda o `Resumo` enquanto a tela o lê. A trava garante que a tela nunca veja uma contagem pela metade.

### Como ele percebe um gargalo

A média do teste inteiro esconde um problema recente, então o Herbus olha os **últimos 3 segundos**. Há dois sinais:

- **Ficou mais lenta:** o tempo de agora é pelo menos 3 vezes o das duas primeiras rodadas e passa de 200 ms.
- **Fila:** há mais respostas atrasadas do que uma rodada inteira. As requisições chegam mais rápido do que a API responde.

O momento do primeiro gargalo fica guardado para o resumo do fim.

### p95 e p99

Coloque as respostas em ordem, da mais rápida para a mais lenta. O **p95** é o tempo que 95% não passaram; o **p99**, o que 99% não passaram. A média mistura quem esperou pouco com quem esperou muito, e o p95 mostra como foi para quase todo mundo.

### Limites

| Limite | Valor | Motivo |
|---|---|---|
| Por segundo, fora do computador | 50 | não derrubar o serviço de outra pessoa |
| Arquivos, fora do computador | 10 MB por segundo | o mesmo |
| Por segundo, no computador | sem limite, com aviso acima de 1.000 | a própria máquina passa a atrasar as medições |
| Por teste | 1 milhão | não encher o disco com o CSV |
| Espera por resposta | 10 segundos | não ficar preso em uma API travada |

Redirecionamentos não são seguidos: o código 301 ou 302 é o resultado, e o teste nunca vai parar em um endereço que você não escolheu.

## As requisições: `internal/requisicao`

| Arquivo | O que faz |
|---|---|
| `requisicao.go` | o formato de uma requisição e a validação |
| `arquivo.go` | salva e carrega a sua lista |
| `tags.go` | troca `@email`, `@nome` e as outras tags |
| `dados.go` e `csv.go` | leem os valores de um `.json` ou `.csv` |
| `completar.go` | põe os campos do arquivo de dados na requisição |
| `importar.go` | traz requisições prontas de um `.json` |
| `anexo.go` | lê os arquivos enviados, como PDF |
| `pasta.go` | lista as pastas para a tela Importar |

**Tags.** Cada envio recebe valores novos. Uma tag repetida na mesma requisição tem o mesmo valor, o que serve para confirmar um e-mail. Se `"@numero"` ocupar um valor inteiro do JSON, as aspas saem e ele vai como número.

**Arquivos.** Com um arquivo anexado, o corpo vira um formulário `multipart/form-data`, e cada item do JSON vira um campo dele. O arquivo é lido uma vez só, e todas as requisições usam os mesmos bytes. Copiar um PDF para cada uma acabaria com a memória.

**Salvar sem perder nada.** A lista é escrita em um arquivo ao lado, que depois troca de nome com o antigo. Se algo falhar no meio, a lista antiga continua inteira. Só o seu usuário consegue ler esse arquivo, porque os cabeçalhos podem ter tokens.

## As telas: `internal/menu`

O [Bubble Tea](https://github.com/charmbracelet/bubbletea) usa a arquitetura Elm, com três peças:

1. **modelo:** tudo o que a tela precisa saber.
2. **Update:** recebe uma tecla ou um quadro da animação e devolve o modelo novo.
3. **View:** transforma o modelo em texto, sem mudar nada.

| Arquivo | O que faz |
|---|---|
| `menu.go` | o modelo, as teclas e o menu principal |
| `view.go` | o painel e a posição de cada coisa |
| `requisicoes.go` | a lista e o formulário |
| `importar.go`, `anexos.go`, `tags.go` | importar, anexar e escolher tags |
| `juntas.go` | marcar várias requisições |
| `teste.go` | detalhes, andamento e resultado |
| `historico.go`, `grafico.go` | testes salvos e gráficos |
| `transicao.go`, `momento.go` | animações e reações rápidas |
| `campo.go` | um campo de texto editável |
| `config.go`, `tema.go`, `logo.go` | aparência |

**Transições.** O estado muda na hora, e só o desenho demora um pouco para acompanhar. Assim a animação nunca atrasa o teclado.

**Segurar a seta.** O terminal não avisa quando uma tecla é solta. O Herbus mede o intervalo entre as repetições: se é curto demais para um dedo, a tecla está presa, e o número acelera.

**Arquivos grandes.** Ler um CSV de 1 milhão de linhas leva cerca de 1 segundo. A leitura acontece em segundo plano, e a tela não trava.

## A personagem: `internal/personagem`

Ela não é uma imagem pronta: é desenhada com curvas a cada quadro. Por isso o cabelo balança e uma expressão vira a outra aos poucos.

Cada caractere Braille guarda 2 pontos de largura por 4 de altura. O pacote `braille` junta os pontos do desenho nesses caracteres, e os gráficos do Histórico usam o mesmo recurso.

## Onde ficam os arquivos

| O quê | Onde |
|---|---|
| Resultados dos testes | `resultados/`, na pasta do Herbus |
| Requisições salvas, cor e fonte | pasta de configurações do usuário (no Linux, `~/.config/herbus`) |
| Exemplos para importar | `exemplos/` |

Os resultados não vão para o Git, porque as URLs podem ter dados seus. Os valores que vêm do seu arquivo de dados também não são anotados na coluna de tags: ela só diz qual linha foi usada.

## Testes

```bash
go test ./...
go test -race ./...
```

O `-race` procura duas goroutines mexendo no mesmo dado sem proteção. Além dos testes comuns:

- **`acaso_test.go`** aperta milhares de teclas ao acaso, em todas as telas e em vários tamanhos de janela, e confere se nada quebra.
- **`envio_test.go`** sobe uma API e confere se o arquivo chegou igual, byte a byte.
- **`TestGuiaParaIA`** importa os exemplos do guia, para ele nunca ficar desatualizado.

## O que ele não faz

- Usar a resposta de uma requisição na outra, como fazer login e pegar o token.
- Enviar XML, texto puro ou formulários `x-www-form-urlencoded`.
- WebSocket e gRPC.
- Conferir o conteúdo da resposta: só o código conta.
