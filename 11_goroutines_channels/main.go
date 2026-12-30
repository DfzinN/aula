package main

import (
	"fmt"
	"time"
)

// produtor só envia (chan<-)
func produtor(n int, out chan<- int) {
	for i := 1; i <= n; i++ {
		out <- i
	}
	close(out) // quem envia, fecha
}

// worker recebe tarefas e envia resultados
func worker(id int, tarefas <-chan int, resultados chan<- string) {
	for t := range tarefas {
		time.Sleep(100 * time.Millisecond) // simula trabalho pesado
		resultados <- fmt.Sprintf("worker %d processou tarefa %d → %d", id, t, t*t)
	}
}

func main() {
	// --- 1. Básico: enviar e receber ---
	ch := make(chan string)
	go func() {
		ch <- "olá da goroutine"
	}()
	fmt.Println(<-ch)

	// --- 2. Produtor/consumidor com range ---
	nums := make(chan int)
	go produtor(5, nums)
	soma := 0
	for n := range nums { // para quando o channel fecha
		soma += n
	}
	fmt.Println("soma:", soma)

	// --- 3. Channel com buffer ---
	buf := make(chan int, 2)
	buf <- 1
	buf <- 2 // não trava: cabe no buffer
	fmt.Println("buffer:", <-buf, <-buf)

	// --- 4. Worker pool ---
	const numTarefas = 9
	const numWorkers = 3

	tarefas := make(chan int, numTarefas)
	resultados := make(chan string, numTarefas)

	for w := 1; w <= numWorkers; w++ {
		go worker(w, tarefas, resultados)
	}

	inicio := time.Now()
	for t := 1; t <= numTarefas; t++ {
		tarefas <- t
	}
	close(tarefas)

	for range numTarefas {
		fmt.Println(<-resultados)
	}
	// 9 tarefas de 100ms com 3 workers ≈ 300ms (e não 900ms)
	fmt.Println("tempo total:", time.Since(inicio).Round(time.Millisecond))
}
