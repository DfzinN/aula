package main

import (
	"cmp"
	"fmt"
	"strconv"
)

type Numero interface {
	~int | ~int64 | ~float64
}

func Somar[T Numero](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

func Maior[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Filtrar[T any](s []T, manter func(T) bool) []T {
	var out []T
	for _, v := range s {
		if manter(v) {
			out = append(out, v)
		}
	}
	return out
}

func Mapear[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

// Struct genérica
type Pilha[T any] struct {
	itens []T
}

func (p *Pilha[T]) Empilhar(v T) {
	p.itens = append(p.itens, v)
}

func (p *Pilha[T]) Desempilhar() (T, bool) {
	var zero T
	if len(p.itens) == 0 {
		return zero, false
	}
	v := p.itens[len(p.itens)-1]
	p.itens = p.itens[:len(p.itens)-1]
	return v, true
}

type Reais float64 // passa em ~float64

func main() {
	fmt.Println(Somar([]int{1, 2, 3}))
	fmt.Println(Somar([]float64{1.5, 2.5}))
	fmt.Println(Somar([]Reais{10.5, 20}))

	fmt.Println(Maior(3, 7), Maior("abacate", "banana"))

	nums := []int{1, 2, 3, 4, 5, 6}
	pares := Filtrar(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println("pares:", pares)

	textos := Mapear(nums, func(n int) string { return "#" + strconv.Itoa(n) })
	fmt.Println("textos:", textos)

	p := &Pilha[string]{}
	p.Empilhar("primeiro")
	p.Empilhar("segundo")
	v, _ := p.Desempilhar()
	fmt.Println("desempilhou:", v)
}
