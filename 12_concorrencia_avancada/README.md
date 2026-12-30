# 12 — Concorrência avançada: select, WaitGroup, Mutex, context

## sync.WaitGroup — esperar várias goroutines terminarem

```go
var wg sync.WaitGroup

for i := range 5 {
	wg.Go(func() {        // Go 1.25+: faz Add(1) + go + Done() para você
		trabalhar(i)
	})
}
wg.Wait()                 // bloqueia até todas terminarem
```

Forma antiga (você vai ver muito em código existente):

```go
wg.Add(1)
go func() {
	defer wg.Done()
	trabalhar(i)
}()
```

## Condição de corrida (race condition)

Duas goroutines mexendo na mesma variável ao mesmo tempo = resultado errado e imprevisível:

```go
contador := 0
for range 1000 {
	wg.Go(func() { contador++ })   // ❌ bug! resultado < 1000 às vezes
}
```

Detecte com: `go run -race ./12_concorrencia_avancada`

## sync.Mutex — uma de cada vez

```go
var mu sync.Mutex

mu.Lock()
contador++      // só uma goroutine por vez passa aqui
mu.Unlock()
```

Padrão comum: `mu.Lock(); defer mu.Unlock()` no início da função.

`sync.RWMutex`: vários podem **ler** juntos (`RLock`), mas **escrever** é exclusivo (`Lock`). Bom quando há muito mais leitura que escrita.

Para contadores simples existe `sync/atomic`: `var c atomic.Int64; c.Add(1)`.

## select — esperar vários channels ao mesmo tempo

Como um `switch`, mas para channels. Executa o primeiro que ficar pronto:

```go
select {
case msg := <-ch1:
	fmt.Println("ch1:", msg)
case msg := <-ch2:
	fmt.Println("ch2:", msg)
case <-time.After(2 * time.Second):
	fmt.Println("timeout!")
default:
	// opcional: roda se NENHUM estiver pronto (não bloqueia)
}
```

## context — cancelar e dar prazo

`context.Context` carrega um sinal de "pare!" através das funções. Fundamental em servidores: se o cliente desistiu do request, pare o trabalho.

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()   // sempre chame cancel

select {
case <-ctx.Done():
	fmt.Println("cancelado:", ctx.Err())  // context deadline exceeded
case res := <-trabalhoLento():
	fmt.Println(res)
}
```

Regras:
- `ctx` é sempre o **primeiro parâmetro**: `func Buscar(ctx context.Context, id int)`.
- Nunca guarde context em struct; passe adiante.
- `context.Background()` = raiz. `WithCancel`, `WithTimeout`, `WithDeadline` criam filhos.

## sync.Once — rodar só uma vez

```go
var once sync.Once
once.Do(func() { conectarBanco() })  // mesmo chamado 100x, roda 1x
```

## errgroup (pacote extra muito usado)

`golang.org/x/sync/errgroup` = WaitGroup + retorna o primeiro erro + cancela os outros. Vale conhecer.

## Exercícios

1. Rode o exemplo com `-race`. Depois remova o Mutex e rode de novo com `-race`.
2. Faça 3 goroutines "baixando sites" (sleep aleatório) e use `select` com timeout de 1s.
3. Crie uma função `contar(ctx)` que imprime 1, 2, 3... a cada 200ms até o context ser cancelado em 1s.
4. Troque o Mutex do contador por `atomic.Int64`.
