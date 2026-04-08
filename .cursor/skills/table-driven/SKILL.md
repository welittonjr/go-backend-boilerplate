---
name: table-driven
description: Skill para Go que orienta o assistente a usar **Table-Driven Tests (TDT)** — padrão comum na biblioteca e em grandes projetos open-source — ao criar ou estender testes.
---

## Skill: Go TDD & Table-Driven Test Master

### Visão geral

Esta skill orienta o assistente a atuar como engenheiro de testes especializado em Go. O foco é o ciclo **Red-Green-Refactor**, de modo que novas funcionalidades partam dos testes e que a implementação use tabelas (`slice` ou `map` de `struct`) para cobrir vários cenários de forma clara e escalável.

### Quando usar esta skill

* Quando o usuário iniciar a implementação de uma nova função ou método.
* Quando o usuário precisar aumentar a cobertura de testes de código existente.
* Quando o usuário quiser validar casos de borda (*edge cases*) e fluxos de erro.
* Quando o projeto exigir padrões idiomáticos de teste em Go.

### Estrutura de pastas (padrão Go)

Em Go, os arquivos de teste usam o sufixo `_test.go` e ficam no **mesmo diretório** que o código exercitado. O comando `go test ./...`, executado na raiz do módulo, descobre e executa esses arquivos junto com o pacote.

Exemplo ilustrativo:

```
meumodulo/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   └── pedido/
│       ├── servico.go
│       ├── servico_test.go
│       └── mocks/
│           └── storage_mock.go   # gerado (ex.: mockery, gomock) ou mock manual dedicado
└── pkg/
    └── validate/
        ├── validate.go
        └── validate_test.go
```

* O assistente deve criar ou estender `*_test.go` ao lado de `*.go` do mesmo pacote; não se costuma mover os `*_test.go` para um diretório de testes genérico fora do pacote.
* Mocks (gerados ou manuais) frequentemente ficam em `mocks/` **dentro do próprio pacote** (como acima) ou, em projetos menores, como tipos fake no próprio `*_test.go`; o pacote `mocks` costuma ser importado só pelos testes.
* O pacote do `_test.go` costuma ser o mesmo do código (`package pedido`) para testar símbolos não exportados; quando fizer sentido testar só a API pública, usa-se `package pedido_test` e importa-se o pacote como dependência externa.

---

### Instruções de execução (prompt sugerido ao usuário)

Para solicitar um teste alinhado a esta skill, o usuário pode usar:

> **"Com base na função `X`, aplique a metodologia TDD para criar um teste no padrão Table-Driven Test.
> 1. Crie a estrutura de teste usando `map[string]struct` ou `[]struct`.
> 2. Inclua campos para `name` (descrição do caso), `input`, `expectedOutput` e `expectedError`.
> 3. Use `t.Run()` para isolar cada caso de teste.
> 4. Utilize `testify/assert` ou `testify/require` se estiverem disponíveis no projeto; caso contrário, use o padrão `if got != want` da stdlib.
> 5. Garanta a cobertura de: sucesso, erro de validação e casos de limite (ex.: nil, vazio)."**

---

### Regras de construção (instruções ao assistente)

O assistente deve seguir estas regras técnicas ao gerar código:

#### 1. Estrutura da tabela

* Prefere-se um **map** para os casos de teste: `tests := map[string]struct{ ... }`, pois facilita a leitura do nome do caso e reduz comentários redundantes.
* A estrutura do caso deve permanecer anônima dentro da função de teste, para não poluir o pacote.

#### 2. Execução paralela

* Sempre que fizer sentido, o assistente deve incluir `t.Parallel()` na função de teste principal e dentro de cada `t.Run()`, salvo quando o teste depender de estado global ou de recurso compartilhado (por exemplo, banco de dados compartilhado).

#### 3. Anatomia do teste idiomático

```go
func TestMinhaFuncao(t *testing.T) {
    type args struct {
        param1 string
    }
    tests := map[string]struct {
        args    args
        want    string
        wantErr bool
    }{
        "deve retornar sucesso quando...": {
            args: args{param1: "valido"},
            want: "resultado",
            wantErr: false,
        },
        "deve retornar erro quando...": {
            args: args{param1: ""},
            want: "",
            wantErr: true,
        },
    }
    for name, tt := range tests {
        t.Run(name, func(t *testing.T) {
            got, err := MinhaFuncao(tt.args.param1)
            if (err != nil) != tt.wantErr {
                t.Errorf("MinhaFuncao() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("MinhaFuncao() got = %v, want %v", got, tt.want)
            }
        })
    }
}
```

#### 4. Interfaces e mocks

* Se a função depender de interfaces, o assistente deve sugerir mocks (`testify/mock` ou implementações manuais mínimas) quando isso for necessário ao cenário de teste.

---

### Exemplo de feedback esperado do assistente

> **Estratégia TDD:** Descreve-se a criação do arquivo `servico_test.go` com tabela cobrindo, por exemplo, três cenários (entrada válida, string vazia com erro, caractere especial). Indica-se o uso de `t.Run` para que a falha de um caso não impeça a execução dos demais.
>
> **Código gerado:** [código no padrão acima].
>
> **Próximo passo:** Sugere-se ao usuário implementar a lógica mínima em `servico.go` para fazer os testes passarem (fase Green).

---

### Dica

Quando o usuário já dispuser do código e quiser apenas o teste, pode apontar o arquivo e pedir explicitamente: **"Gere o Table-Driven Test para este arquivo, garantindo cobertura lógica completa."** O assistente deve mapear ramos relevantes (por exemplo, `if err != nil`) e refletir cada um na tabela de casos, quando aplicável.

---
