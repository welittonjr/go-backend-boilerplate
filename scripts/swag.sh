#!/bin/bash
# script para atualizar o swag do projeto

CONTAINER_NAME="container-golang"

if docker ps --filter name="$CONTAINER_NAME" -q >/dev/null; then

    # docker exec -it "$CONTAINER_NAME" sh -c "swag init -g cmd/webserver/main.go"
    docker exec -it "$CONTAINER_NAME" sh -c "swag init -g cmd/webserver/main.go -o ./api"
    docker exec -it "$CONTAINER_NAME" sh -c "chown -R 1000:1000 ./api"

else
  echo "O contêiner não está em execução."
fi
