package matematica

import (
	"errors"
	"fmt"
	"testing"
)

// Teste simples
func TestSomar(t *testing.T) {
	got := Somar(2, 3)
	want := 5
	if got != want {
		t.Errorf("Somar(2, 3) = %d; queria %d", got, want)
	}
}

// Table-driven test
func TestEhPar(t *testing.T) {
	casos := []struct {
		nome string
		n    int
		want bool
	}{
		{"zero", 0, true},
		{"positivo par", 4, true},
		{"ímpar", 7, false},
		{"negativo par", -2, true},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := EhPar(c.n); got != c.want {
				t.Errorf("EhPar(%d) = %v; queria %v", c.n, got, c.want)
			}
		})
	}
}

// Testando erros
func TestDividir(t *testing.T) {
	r, err := Dividir(10, 2)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if r != 5 {
		t.Errorf("Dividir(10, 2) = %v; queria 5", r)
	}

	_, err = Dividir(1, 0)
	if !errors.Is(err, ErrDivisaoPorZero) {
		t.Errorf("esperava ErrDivisaoPorZero, veio %v", err)
	}
}

// Benchmark: go test -bench=. ./14_testes/...
func BenchmarkFibonacci(b *testing.B) {
	for b.Loop() {
		Fibonacci(20)
	}
}

// Example: vira documentação e também é testado
func ExampleSomar() {
	fmt.Println(Somar(1, 2))
	// Output: 3
}
