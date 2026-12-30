// Package calculadora tem operações matemáticas simples.
// (O comentário acima do package vira a documentação: rode `go doc ./10_pacotes_modulos/calculadora`)
package calculadora

// Somar é pública (começa com maiúscula).
func Somar(a, b int) int {
	return a + b
}

// Subtrair é pública.
func Subtrair(a, b int) int {
	return a - b
}

// Media usa a função privada somarTodos.
func Media(nums ...int) float64 {
	if len(nums) == 0 {
		return 0
	}
	return float64(somarTodos(nums)) / float64(len(nums))
}

// somarTodos é privada: só pode ser usada dentro deste pacote.
func somarTodos(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
