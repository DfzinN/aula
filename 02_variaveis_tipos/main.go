package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Constantes podem ficar fora das funções
const Pi = 3.14159

const (
	Pequeno = iota // 0
	Medio          // 1
	Grande         // 2
)

func main() {
	// --- Declaração ---
	var nome string = "Ana"
	var idade = 30
	cidade := "Recife"
	fmt.Println(nome, idade, cidade)

	// --- Valor zero ---
	var contador int
	var texto string
	var ativo bool
	fmt.Printf("zero: %d %q %t\n", contador, texto, ativo)

	// --- Ver o tipo ---
	altura := 1.75
	fmt.Printf("altura é do tipo %T\n", altura)

	// --- Conversões ---
	i := 10
	f := float64(i) / 3
	fmt.Printf("%.2f\n", f)

	s := strconv.Itoa(42)
	fmt.Println("string:", s+"!")

	n, err := strconv.Atoi("123")
	if err != nil {
		fmt.Println("erro:", err)
	}
	fmt.Println("número + 1 =", n+1)

	_, err = strconv.Atoi("abc") // _ ignora o valor
	fmt.Println("converter 'abc':", err)

	// --- Constantes ---
	fmt.Println("Pi:", Pi, "Tamanhos:", Pequeno, Medio, Grande)

	// --- Strings ---
	palavra := "Olá"
	fmt.Println("bytes:", len(palavra), "caracteres:", len([]rune(palavra)))
	fmt.Println(strings.ToUpper(palavra))
	fmt.Println(strings.Contains("golang", "lang"))
	fmt.Println(strings.Split("a,b,c", ","))
}
