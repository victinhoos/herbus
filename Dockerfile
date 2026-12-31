# Etapa 1: compila o programa.
FROM golang:1.26-alpine AS compilador
WORKDIR /codigo

# As dependências vêm antes do código, para não serem baixadas a cada mudança.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Sem CGO, o programa não depende de nada do sistema e roda em uma imagem vazia. O
# timetzdata leva os fusos horários junto, porque ela não tem nenhum.
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /saida/herbus . \
	&& mkdir -p /saida/dados/config /saida/dados/resultados \
	&& chmod 777 /saida/dados/config /saida/dados/resultados

# Etapa 2: a imagem final só tem o programa, os certificados HTTPS e as pastas.
FROM scratch
COPY --from=compilador /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=compilador /saida/ /
ENV XDG_CONFIG_HOME=/dados/config
# O Importar começa na pasta do usuário, que aqui é a dos exemplos.
ENV HOME=/dados/exemplos
WORKDIR /dados
USER 1000:1000
ENTRYPOINT ["/herbus"]
