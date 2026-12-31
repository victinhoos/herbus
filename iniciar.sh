#!/usr/bin/env bash
# Abre o Herbus no Linux.
#
#   ./iniciar.sh          usa o Go; sem ele, o programa já compilado ou o Docker
#   ./iniciar.sh docker   usa o Docker
cd "$(dirname "$(readlink -f "$0")")" || exit 1 # os resultados ficam nesta pasta

falhou() {
	echo "$1"
	[ -t 0 ] && read -rp "Aperte enter para fechar."
	exit 1
}

tem() { command -v "$1" >/dev/null; }

com_docker() {
	tem docker || falhou "O Docker não está instalado: https://docs.docker.com/get-docker"
	docker info >/dev/null 2>&1 || falhou "O Docker está fechado, ou o seu usuário não pode usá-lo."
	echo "Preparando o Herbus no Docker. A primeira vez demora mais..."
	export GID UID # os resultados ficam no nome de quem abriu
	GID=$(id -g)
	docker compose build --quiet || falhou "Não consegui montar a imagem do Herbus."
	docker compose run --rm herbus || falhou "O Herbus fechou com um erro."
}

com_go() {
	echo "Preparando o Herbus..."
	go build -o herbus . || falhou "Não consegui compilar o Herbus."
	./herbus || falhou "O Herbus fechou com um erro."
}

case "${1:-}" in
docker) com_docker ;;
"")
	if tem go; then
		com_go
	elif [ -f herbus ]; then
		./herbus || falhou "O Herbus fechou com um erro."
	elif tem docker; then
		com_docker
	else
		falhou "Instale o Go (https://go.dev/dl) ou o Docker para abrir o Herbus."
	fi
	;;
*) falhou "Use: iniciar.sh ou iniciar.sh docker" ;;
esac
