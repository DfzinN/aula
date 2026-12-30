package main

import (
	"fmt"

	// nome do módulo (go.mod) + caminho da pasta
	"aulagolang/10_pacotes_modulos/calculadora"
)

func main() {
	fmt.Println("2 + 3 =", calculadora.Somar(2, 3))
	fmt.Println("10 - 4 =", calculadora.Subtrair(10, 4))
	fmt.Println("média:", calculadora.Media(7, 8, 9))

	// Isto NÃO compila, pois somarTodos é privada:
	// calculadora.somarTodos([]int{1, 2})
}
