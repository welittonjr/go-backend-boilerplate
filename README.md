
# [Nome do Projeto]
===============================
descrição do projeto


🚀 Tecnologias Utilizadas
-------------------------

-   **GO v1.21**
-   **Docker**
-   **Gin Framework**
-   **MySQL**
-   **Swag** (para documentação da API)

⚡ Executando o Projeto
----------------------

### 🔹 Com Docker

```bash
make up
```

### 🔹 Sem Docker

1.  Criar a pasta `vendor`:

```bash
go mod vendor
```

2.  Criar um link simbólico para o arquivo de configuração:

```bash
ln -s configs/development.env .env
```

3.  Executar o projeto com Go:

```bash
go run cmd/webserver/main.go
```

📖 Atualizando a Documentação do Swag
-------------------------------------
```bash
http://127.0.0.1:9000/swagger/index.html
```

### 🔹 Sem Docker

1.  Instalar o Swag na máquina:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.2
```

2.  Gerar a documentação:

```bash
swag init -g cmd/webserver/main.go -o ./api
```

### 🔹 Com Docker

```bash
./scripts/swag.sh
```

🛠️ Análise de Cobertura de Testes
----------------------------------

Para verificar a cobertura de testes do projeto:

```bash
# Analisar a porcentagem de cobertura por arquivo
go test ./... -cover

# Analisar pontos sem cobertura
go test ./... -coverprofile=coverage.out
# Cria um relatorio em html
go tool cover -html=coverage.out -o coverage.html
```

📌 Queues - Processamento Local
-------------------------------

### 🔹 Comando de ajuda

```bash
go run ./cmd/cli/main.go help
```

### Processar fila - [nome-da-fila]
```bash
go run ./cmd/cli/main.go product:process --payload=""
```



