package main

import (
	"errors"
	"fmt"
	"os"
)

// Erro sentinela
var ErrSaldoInsuficiente = errors.New("saldo insuficiente")

// Erro personalizado
type ErroValidacao struct {
	Campo  string
	Motivo string
}

func (e *ErroValidacao) Error() string {
	return fmt.Sprintf("campo %q inválido: %s", e.Campo, e.Motivo)
}

func sacar(saldo, valor float64) (float64, error) {
	if valor > saldo {
		return saldo, fmt.Errorf("sacar %.2f: %w", valor, ErrSaldoInsuficiente)
	}
	return saldo - valor, nil
}

func validarIdade(i int) error {
	if i < 0 || i > 150 {
		return &ErroValidacao{Campo: "idade", Motivo: "fora do intervalo 0-150"}
	}
	return nil
}

func lerConfig(caminho string) error {
	_, err := os.ReadFile(caminho)
	if err != nil {
		return fmt.Errorf("ler config: %w", err)
	}
	return nil
}

func acessoSeguro(s []int, i int) (v int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recuperado do panic:", r)
			v = -1
		}
	}()
	return s[i]
}

func main() {
	// errors.Is
	_, err := sacar(100, 200)
	if errors.Is(err, ErrSaldoInsuficiente) {
		fmt.Println("erro:", err)
	}

	// errors.As
	err = validarIdade(200)
	var ev *ErroValidacao
	if errors.As(err, &ev) {
		fmt.Println("validação falhou no campo:", ev.Campo, "|", err)
	}

	// erro embrulhado com contexto
	if err := lerConfig("nao_existe.json"); err != nil {
		fmt.Println(err)
		fmt.Println("é 'arquivo não existe'?", errors.Is(err, os.ErrNotExist))
	}

	// panic + recover
	v := acessoSeguro([]int{1, 2, 3}, 10)
	fmt.Println("valor retornado:", v, "— o programa continuou!")
}
