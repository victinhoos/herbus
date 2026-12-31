# Herbus

Teste de carga para APIs, direto no terminal, com uma personagem que reage ao que a sua API está fazendo.

![O Herbus testando uma API que fica lenta no meio do teste](docs/herbus.gif)

Você escolhe uma requisição, quantas por segundo e por quanto tempo. O Herbus dispara, mede cada resposta e mostra na hora se a API aguenta. Se ela travar, o rosto da personagem muda e ela diz o que viu.

Fiz este projeto para aprender Go na prática: concorrência, HTTP, testes e interface de terminal.

## O que ele faz

- **Dispara requisições em rodadas:** 100 por segundo são 100 ao mesmo tempo, a cada segundo.
- **Testa várias juntas**, como um GET e um POST no mesmo teste.
- **Aponta gargalos:** percebe quando a API fica mais lenta do que no começo ou quando as requisições se acumulam.
- **Mostra p95, p99 e gráficos** de cada teste, no Histórico.
- **Salva tudo em CSV**, uma linha por requisição, pronto para abrir em uma planilha.
- **Troca os dados a cada envio** com tags, como `@email` e `@nome`, ou com as linhas de um `.csv` seu.
- **Envia arquivos**, como PDF e fotos.
- **Importa requisições de um `.json`**, que uma IA pode escrever para você com o [guia](GUIA-PARA-IA.md).

## Como abrir

Precisa do [Go](https://go.dev/dl) 1.26 ou do [Docker](https://docs.docker.com/get-docker).

```bash
git clone https://github.com/victinhoos/herbus.git
cd herbus
./iniciar.sh
```

| Sistema | Com o Go | Com o Docker |
|---|---|---|
| Linux | `./iniciar.sh` | `./iniciar.sh docker` |
| Windows | `iniciar.bat` | `iniciar.bat docker` |

A janela do terminal precisa de pelo menos 42 colunas por 14 linhas. A personagem aparece quando sobra espaço ao lado.

## Primeiro teste

O Herbus já vem com uma API de exemplo, a **Hello World**, que abre junto com ele.

1. Abra **Play** e aperte **enter** no cartão **Hello World**.
2. Ajuste o **Tamanho** (quantas por segundo) e o tempo com as setas ou digitando.
3. Vá até **Iniciar** e aperte **enter**.
4. No fim, aperte **g** para ver os gráficos.

## O que cada reação quer dizer

| Expressão | A API está |
|---|---|
| Focada | começando a responder |
| Feliz | rápida e sem erros |
| Preocupada | lenta, com poucos erros ou piorando |
| Assustada | com 10% de erros ou mais, ou com a fila crescendo |
| Morta | fora do ar, depois de já ter respondido |
| Triste | sem responder nada desde o começo |

## Teclas

| Onde | Tecla | O que faz |
|---|---|---|
| Em tudo | setas, **enter**, **esc** | mover, escolher, voltar |
| Requisições | **espaço** ou **alt + enter** | marcar para testar junto |
| Requisições | **i** / **t** | importar um arquivo / ver as tags |
| Formulário | **ctrl + s** / **ctrl + t** / **ctrl + o** | salvar / pôr uma tag / anexar um arquivo |
| Detalhes | **e** / **x** | editar / apagar |
| Resultado | **g** | ver os gráficos |

## Use com responsabilidade

Teste só APIs suas ou que você tenha permissão para testar. Para endereços fora do seu computador, o Herbus pede uma confirmação e limita a 50 requisições por segundo. No próprio computador não há limite por segundo, mas acima de 1.000 ele avisa: a sua máquina pode virar o gargalo e estragar a medição.

## Para quem vai mexer no código

```bash
go test ./...
```

O documento [Como o Herbus funciona](docs/COMO-FUNCIONA.md) explica cada parte do projeto e o porquê das decisões.

Feito com [Bubble Tea](https://github.com/charmbracelet/bubbletea) e [Lip Gloss](https://github.com/charmbracelet/lipgloss).
