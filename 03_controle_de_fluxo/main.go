package main

import (
	"fmt"
	"strconv"
)

func main() {
	// --- if / else ---
	idade := 15
	if idade >= 18 {
		fmt.Println("maior de idade")
	} else if idade >= 12 {
		fmt.Println("adolescente")
	} else {
		fmt.Println("criança")
	}

	// --- if com inicialização ---
	if n, err := strconv.Atoi("42"); err == nil {
		fmt.Println("convertido:", n)
	}

	// --- for clássico ---
	for i := 0; i < 3; i++ {
		fmt.Println("clássico", i)
	}

	// --- for estilo while ---
	x := 1
	for x < 100 {
		x *= 2
	}
	fmt.Println("x passou de 100:", x)

	// --- for infinito com break ---
	tentativas := 0
	for {
		tentativas++
		if tentativas == 3 {
			break
		}
	}
	fmt.Println("tentativas:", tentativas)

	// --- continue: pula os pares ---
	for i := range 10 {
		if i%2 == 0 {
			continue
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

	// --- range em slice ---
	frutas := []string{"maçã", "banana", "uva"}
	for i, f := range frutas {
		fmt.Println(i, f)
	}

	// --- switch ---
	dia := "domingo"
	switch dia {
	case "sábado", "domingo":
		fmt.Println("fim de semana")
	default:
		fmt.Println("dia útil")
	}

	// --- switch sem variável ---
	nota := 8.5
	switch {
	case nota >= 9:
		fmt.Println("conceito A")
	case nota >= 7:
		fmt.Println("conceito B")
	default:
		fmt.Println("conceito C")
	}
}
