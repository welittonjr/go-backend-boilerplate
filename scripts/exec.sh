#!/bin/bash

CONTAINER_NAME="container-golang"

if docker ps --filter name="$CONTAINER_NAME" -q >/dev/null; then
    if [ -z "$1" ]; then
        echo "Nenhum comando fornecido."
        exit 1
    fi
    docker exec -it "$CONTAINER_NAME" sh -c "$1"
else
    echo "O contêiner não está em execução."
fi
