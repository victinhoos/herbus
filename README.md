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

## Como instalar

Escolha **um** dos dois jeitos: com o Go ou com o Docker. Nos dois, você também precisa do [Git](https://git-scm.com/downloads).

### Linux

1. Instale o [Go](https://go.dev/doc/install) 1.26 ou mais novo, **ou** o [Docker](https://docs.docker.com/engine/install/). Para conferir:

   ```bash
   go version
   ```

2. Baixe o Herbus:

   ```bash
   git clone https://github.com/victinhoos/herbus.git
   cd herbus
   ```

3. Abra:

   ```bash
   ./iniciar.sh
   ```

   Com o Docker, use `./iniciar.sh docker`.

### Windows

1. Instale o [Go](https://go.dev/dl) 1.26 ou mais novo (o arquivo `.msi`), **ou** o [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/). Depois, feche o terminal e abra outro, para ele encontrar o programa novo.

2. No **Terminal do Windows**, baixe o Herbus:

   ```bat
   git clone https://github.com/victinhoos/herbus.git
   cd herbus
   ```

3. Abra com dois cliques em `iniciar.bat` ou pelo terminal:

   ```bat
   .\iniciar.bat
   ```

   Com o Docker, abra o Docker Desktop antes e use `.\iniciar.bat docker`.

A primeira vez demora mais, porque ele baixa as dependências e compila. Nas próximas, o mesmo comando abre rápido.

### Se algo der errado

| O que aparece | O que fazer |
|---|---|
| "Instale o Go ou o Docker para abrir o Herbus" | Nenhum dos dois foi encontrado. Instale um e abra outro terminal |
| "O Docker está fechado, ou o seu usuário não pode usá-lo" | Abra o Docker. No Linux, o seu usuário precisa [ter permissão](https://docs.docker.com/engine/install/linux-postinstall/) |
| `Permission denied` ao abrir o `iniciar.sh` | Rode `chmod +x iniciar.sh` |
| A personagem não aparece | Aumente a janela do terminal ou diminua a fonte |
| "a API Hello World não abriu" | Já há outro Herbus aberto, ou outro programa usa a porta 8099 |

A janela precisa de pelo menos 42 colunas por 14 linhas.

### Atualizar e remover

Para atualizar, rode `git pull` na pasta do Herbus e abra de novo. Para remover, apague a pasta. As requisições salvas ficam na sua pasta de configurações (no Linux, `~/.config/herbus`).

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
