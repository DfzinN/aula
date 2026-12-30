package main

import (
	"errors"
	"fmt"
)

func somar(a, b int) int {
	return a + b
}

// Múltiplos retornos: valor + erro
func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero")
	}
	return a / b, nil
}

// Retorno nomeado
func retangulo(l, a float64) (area, perimetro float64) {
	area = l * a
	perimetro = 2 * (l + a)
	return
}

// Variádica
func somaTudo(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Recebe uma função como parâmetro
func aplicar(x int, f func(int) int) int {
	return f(x)
}

// Retorna uma função (closure)
func contador() func() int {
	c := 0
	return func() int {
		c++
		return c
	}
}

func main() {
	fmt.Println("somar:", somar(2, 3))

	if r, err := dividir(10, 2); err == nil {
		fmt.Println("10/2 =", r)
	}
	if _, err := dividir(1, 0); err != nil {
		fmt.Println("erro:", err)
	}

	area, per := retangulo(3, 4)
	fmt.Println("área:", area, "perímetro:", per)

	fmt.Println("somaTudo:", somaTudo(1, 2, 3, 4))
	lista := []int{10, 20}
	fmt.Println("somaTudo(lista...):", somaTudo(lista...))

	dobro := func(x int) int { return x * 2 }
	fmt.Println("aplicar dobro em 5:", aplicar(5, dobro))

	prox := contador()
	fmt.Println(prox(), prox(), prox())

	// defer: roda no fim de main, em ordem inversa
	defer fmt.Println("defer 1 (último a rodar)")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3 (primeiro a rodar)")
	fmt.Println("fim do main")
}
