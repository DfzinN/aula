// Package matematica tem funções simples para praticar testes.
package matematica

import "errors"

var ErrDivisaoPorZero = errors.New("divisão por zero")

func Somar(a, b int) int {
	return a + b
}

func EhPar(n int) bool {
	return n%2 == 0
}

func Dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisaoPorZero
	}
	return a / b, nil
}

// Fibonacci recursivo (lento de propósito, para o benchmark)
func Fibonacci(n int) int {
	if n < 2 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}
