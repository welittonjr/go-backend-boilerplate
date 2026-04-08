---
name: codereview
description: Para Code Review de Go, focada no **idiomaticidade** da linguagem (o "Go Way") e na detecção de problemas comuns em sistemas distribuídos, como vazamento de goroutines e tratamento de erros
---

## 🛠️ Skill: Go Expert Code Reviewer

### Visão Geral
Esta skill transforma o agente em um Engenheiro de Software Senior especializado em Golang. O objetivo é realizar um Code Review profundo em uma branch específica, focando em performance, concorrência segura, tratamento de erros idiomático.

### Quando usar esta Skill
* Quando o usuário solicitar um codereview.
* Ao finalizar uma refatoração complexa em uma branch local.
* Quando precisar garantir que padrões de design do projeto estão sendo seguidos.
* Para identificar possíveis *race conditions* ou *memory leaks* em código novo.

---

### Instruções de execução (agente)

Ao aplicar esta skill, seguir **nesta ordem**:

1. **Definir escopo do review** (perguntar só se o usuário não deixou claro):
   - **Diff de branch:** base típica `main` ou a branch que o usuário indicar.
   - **Arquivos/staged:** alterações locais (`git diff`, `git diff --cached`) ou paths `@` no chat.
   - **Sem git:** revisar apenas os arquivos abertos ou anexados.

2. **Coletar o código a analisar** (executar no repositório quando fizer sentido):
   - `git fetch` se precisar comparar com remoto.
   - `git diff <base>...HEAD` ou `git diff <base>..<branch>` para o intervalo acordado.
   - `go test -race ./...` quando houver testes e o diff tocar concorrência ou pacotes críticos (avisar se falhar ou se não houver módulo Go).

3. **Mapear o diff:** listar arquivos/pacotes alterados; priorizar mudanças em I/O (DB, HTTP), `context`, goroutines e APIs públicas.

4. **Aplicar as regras da seção "Regras de análise"** a cada trecho relevante; citar **localização** (arquivo e, se possível, função ou trecho).

5. **Entregar o feedback** conforme a seção **Formato de saída**; evitar elogios genéricos — focar em riscos, violações idiomáticas e sugestões acionáveis.

**Se o usuário pedir só um “prompt pronto”:** colar o bloco da seção **Prompt opcional para o usuário**.

---

### Prompt opcional para o usuário

Texto curto que o usuário pode colar no chat (ajustar branch e base):

```text
Code review Go: use a skill codereview. Compare minha branch com @main (ou diga qual base).
Priorize: erros e wrapping (%w), contexto e cancelamento, concorrência e goroutines, performance e cópias desnecessárias, idiomaticidade.
Para cada ponto: severidade, arquivo/trecho, problema, sugestão com exemplo de código se couber.
```

---

### Formato de saída

Estruturar a resposta assim (adaptar quantidade de itens ao diff):

```markdown
## Resumo
[1–3 frases: o que mudou e o principal risco ou qualidade geral]

## Achados
### [Crítico|Alto|Médio|Baixo] — título curto
- **Onde:** `caminho/arquivo.go` (função ou trecho)
- **Problema:** …
- **Sugestão:** …
- **Exemplo (opcional):** bloco Go mínimo

## Checklist rápido
- [ ] Erros tratados; defers após checagem de erro
- [ ] Contexto propagado em I/O e limites de tempo
- [ ] Goroutines com cancelamento/join; loops e closures seguros
```

---

### Regras de análise (system instructions)

Ao realizar o review, aplicar os seguintes critérios técnicos:

#### 1. Erros e defers
* **Check:** Retornos `error` checados antes de usar valores dependentes?
* **Check:** `defer` de fechamento (`rows.Close`, `resp.Body.Close`, etc.) só depois de confirmar sucesso na abertura?
* **Check:** Ao propagar/encadear, usar `fmt.Errorf("…: %w", err)` (ou equivalente) para preservar a cadeia; `errors.New`/`errors.Is` continuam idiomáticos para erros sentinela ou simples.
* **Critério:** Não aceitar ignorar erro com `_` em código de produção sem justificativa explícita.

#### 2. Structs e Interfaces
* **Check:** As interfaces estão definidas no lado do **consumidor** (onde são usadas) e não no lado do produtor (onde a implementação está)?
* **Check:** Structs grandes estão sendo passadas por ponteiro para evitar cópia de memória?

#### 3. Contexto e SQL
* **Check:** Todas as chamadas de banco de dados e APIs externas estão recebendo `ctx context.Context`?
* **Check:** Consultas SQL estão usando *Prepared Statements* ou parâmetros (`?`) para evitar SQL Injection?

#### 4. Concorrência (Goroutines)
* **Check:** Existe um mecanismo de saída para a goroutine? (Evitar vazamento de memória).
* **Check:** Variáveis de loop estão sendo passadas como parâmetros para goroutines dentro de loops (evitar o problema comum de referência de memória)?

---

### Exemplo de feedback esperado do Cursor:

> ❌ **Ponto de Melhoria:** No arquivo `repository.go`, você está usando `fmt.Errorf("erro: %v", err)`.
> 
> ✅ **Sugestão:** Use `%w` para permitir o embrulho de erros (*error wrapping*), facilitando o uso de `errors.Is` ou `errors.As` no futuro: `fmt.Errorf("erro ao buscar parceiro: %w", err)`.
>
> ❌ **Ponto de Melhoria:** Você iniciou uma goroutine dentro do loop sem passar o iterador.
> 
> ✅ **Sugestão:**
> ```go
> for _, v := range items {
>     go func(val Item) { // Passe val como parâmetro
>         process(val)
>     }(v)
> }
> ```

---

### Dicas adicionais (git e terminal)

* **`main...HEAD`** (três pontos): diff desde o ancestral comum com `main` — útil para PR/branch atual.
* **`main..feature/x`** (dois pontos): diff entre pontas das branches — usar quando o usuário pedir comparação explícita entre refs.
* Arquivo único: `git diff main...HEAD -- caminho/arquivo.go`.
* Se o diff já estiver colado no chat ou na saída do terminal, analisar esse conteúdo diretamente (sem repetir `git diff` se for redundante).