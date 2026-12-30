package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Contador seguro para várias goroutines
type Contador struct {
	mu    sync.Mutex
	valor int
}

func (c *Contador) Incrementar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.valor++
}

func trabalhoLento(d time.Duration) <-chan string {
	ch := make(chan string, 1)
	go func() {
		time.Sleep(d)
		ch <- fmt.Sprintf("terminou em %v", d)
	}()
	return ch
}

func contar(ctx context.Context) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	n := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Println("contar parou:", ctx.Err())
			return
		case <-ticker.C:
			n++
			fmt.Println("contando", n)
		}
	}
}

func main() {
	// --- WaitGroup + Mutex ---
	var wg sync.WaitGroup
	c := &Contador{}
	for range 1000 {
		wg.Go(c.Incrementar)
	}
	wg.Wait()
	fmt.Println("contador (deve ser 1000):", c.valor)

	// --- select: o que chegar primeiro ---
	rapido := trabalhoLento(100 * time.Millisecond)
	lento := trabalhoLento(500 * time.Millisecond)
	select {
	case r := <-rapido:
		fmt.Println("rápido:", r)
	case r := <-lento:
		fmt.Println("lento:", r)
	}

	// --- select com timeout ---
	select {
	case r := <-trabalhoLento(2 * time.Second):
		fmt.Println(r)
	case <-time.After(300 * time.Millisecond):
		fmt.Println("timeout! desisti de esperar")
	}

	// --- context com timeout ---
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	contar(ctx)
}
