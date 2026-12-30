# 11 — Goroutines e Channels (concorrência)

## Goroutine = função rodando "ao mesmo tempo"

Coloque `go` antes da chamada:

```go
go fazerAlgo()   // dispara e segue em frente, sem esperar
```

- É **levíssima** (começa com ~2KB). Dá para ter **milhares** ou até milhões.
- Quando o `main` termina, **todas as goroutines morrem**, terminadas ou não.

```go
func main() {
	go fmt.Println("oi")
	// main acabou → provavelmente "oi" nem aparece!
}
```

Então precisamos de um jeito de **esperar** e de **comunicar**. Entram os channels.

## Channel = cano para goroutines conversarem

```go
ch := make(chan int)    // cano de ints

go func() {
	ch <- 42            // ENVIA 42 no cano
}()

valor := <-ch           // RECEBE do cano (espera até chegar algo)
fmt.Println(valor)
```

Lembre a seta: o dado **vai na direção da seta**.
- `ch <- v` → v entra no channel
- `v := <-ch` → sai do channel para v

> "Não comunique compartilhando memória; compartilhe memória comunicando." — lema do Go

## Channel sem buffer x com buffer

```go
ch := make(chan int)      // sem buffer: quem envia ESPERA alguém receber
ch := make(chan int, 3)   // buffer 3: dá para enviar 3 sem ninguém receber
```

Sem buffer = um "aperto de mão" (sincroniza as duas goroutines).

## Fechando e percorrendo

```go
close(ch)              // avisa: "não vem mais nada"

for v := range ch {    // lê até o channel ser fechado
	fmt.Println(v)
}

v, ok := <-ch          // ok = false se fechado e vazio
```

- Só quem **envia** deve fechar.
- Enviar em channel fechado = panic.

## Direção do channel (deixa o código mais seguro)

```go
func produtor(out chan<- int) { }   // só pode ENVIAR
func consumidor(in <-chan int) { }  // só pode RECEBER
```

## Deadlock

Se todas as goroutines ficam esperando e ninguém envia/recebe, o Go detecta e para:

```
fatal error: all goroutines are asleep - deadlock!
```

Exemplo clássico: `ch := make(chan int); ch <- 1` no main, sem ninguém para receber.

## Padrão: worker pool

Vários workers pegando tarefas do mesmo channel. Está no `main.go` desta aula. É o padrão mais usado na vida real (processar arquivos, requests, etc. em paralelo).

## Exercícios

1. Lance 5 goroutines que enviam seu número num channel; o main recebe e imprime os 5.
2. Crie um produtor que envia 1..10 e fecha o channel; o consumidor soma com `for range`.
3. Provoque um deadlock de propósito e leia a mensagem.
4. No worker pool do exemplo, mude o número de workers de 3 para 1 e depois 10. Compare o tempo.
