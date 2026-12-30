# 16 — API REST com a biblioteca padrão

Go cria servidores HTTP de produção **sem framework**. Desde o Go 1.22 o roteador padrão aceita método e parâmetros na rota.

## Servidor mínimo

```go
func main() {
	http.HandleFunc("GET /ola", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Olá!")
	})
	http.ListenAndServe(":8080", nil)
}
```

- `w http.ResponseWriter` → onde você **escreve** a resposta
- `r *http.Request` → o que o cliente **enviou** (URL, headers, body)

Cada request roda **em sua própria goroutine** automaticamente. Por isso dados compartilhados precisam de Mutex (aula 12).

## Rotas (Go 1.22+)

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /tarefas", listar)
mux.HandleFunc("POST /tarefas", criar)
mux.HandleFunc("GET /tarefas/{id}", buscar)
mux.HandleFunc("DELETE /tarefas/{id}", apagar)

// dentro do handler:
id := r.PathValue("id")          // parâmetro da rota
q := r.URL.Query().Get("busca")  // ?busca=xxx
```

## Responder JSON

```go
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated)   // 201 (opcional; padrão é 200)
json.NewEncoder(w).Encode(dado)
```

Ordem importa: **headers → WriteHeader → corpo**.

## Ler JSON do corpo

```go
var t Tarefa
if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
	http.Error(w, "json inválido", http.StatusBadRequest)
	return
}
```

## Status HTTP mais usados

| Código | Constante | Quando |
|--------|-----------|--------|
| 200 | `StatusOK` | deu certo |
| 201 | `StatusCreated` | criou algo |
| 204 | `StatusNoContent` | deu certo, sem corpo (ex.: delete) |
| 400 | `StatusBadRequest` | cliente mandou dado errado |
| 404 | `StatusNotFound` | não existe |
| 500 | `StatusInternalServerError` | erro no servidor |

## Middleware — código que roda antes/depois de todo handler

```go
func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(inicio))
	})
}

http.ListenAndServe(":8080", logger(mux))
```

Usado para: log, autenticação, CORS, recuperar de panic.

## Testando a API desta aula

Rode o servidor:

```bash
go run ./16_api_http
```

Em outro terminal:

```bash
curl localhost:8080/tarefas
curl -X POST localhost:8080/tarefas -d '{"titulo":"Estudar Go"}'
curl localhost:8080/tarefas/1
curl -X PATCH localhost:8080/tarefas/1/concluir
curl -X DELETE localhost:8080/tarefas/1
```

`Ctrl+C` para parar o servidor.

## Cliente HTTP (consumir APIs)

```go
resp, err := http.Get("https://api.github.com")
if err != nil { return err }
defer resp.Body.Close()
json.NewDecoder(resp.Body).Decode(&destino)
```

Em produção, crie um cliente com timeout: `c := &http.Client{Timeout: 10 * time.Second}`.

## E os frameworks (Gin, Echo, Chi, Fiber)?

Existem e são populares, mas com o roteador do Go 1.22+ você precisa deles bem menos. Aprenda a biblioteca padrão primeiro; qualquer framework vira fácil depois.

## Próximos passos de estudo

- Banco de dados: `database/sql` + driver (`github.com/jackc/pgx` para Postgres)
- Logs estruturados: pacote `log/slog`
- Encerramento gracioso: `http.Server.Shutdown(ctx)`

## Exercícios

1. Adicione `PUT /tarefas/{id}` para editar o título.
2. Adicione filtro `GET /tarefas?concluida=true`.
3. Valide: título vazio retorna 400.
4. Crie um middleware que exige o header `X-API-Key: segredo`, senão retorna 401.
