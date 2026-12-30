# 04 — Funções

## Básico

```go
func somar(a int, b int) int {
	return a + b
}

func somar2(a, b int) int { // parâmetros do mesmo tipo: tipo uma vez só
	return a + b
}
```

Formato: `func nome(parâmetros) tipoDeRetorno { ... }`

## Múltiplos retornos (marca registrada do Go)

```go
func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero")
	}
	return a / b, nil
}

resultado, err := dividir(10, 2)
if err != nil {
	// tratar erro
}
```

Esse padrão `valor, err` aparece em **todo lugar** no Go. Acostume-se.

## Retorno nomeado

```go
func retangulo(l, a float64) (area, perimetro float64) {
	area = l * a
	perimetro = 2 * (l + a)
	return // retorna area e perimetro automaticamente
}
```

Use só em funções curtas, senão fica confuso.

## Funções variádicas (quantidade variável de argumentos)

```go
func somaTudo(nums ...int) int {   // nums é um []int
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

somaTudo(1, 2, 3)
lista := []int{4, 5}
somaTudo(lista...)   // "espalha" o slice
```

## Funções são valores

Você pode guardar função em variável e passar como parâmetro:

```go
dobro := func(x int) int { return x * 2 }

func aplicar(x int, f func(int) int) int {
	return f(x)
}
aplicar(5, dobro) // 10
```

## Closures

Função que "lembra" das variáveis de onde foi criada:

```go
func contador() func() int {
	c := 0
	return func() int {
		c++
		return c
	}
}

prox := contador()
prox() // 1
prox() // 2
```

## defer — "execute isso no final"

`defer` adia a execução até a função atual terminar. Usado para **limpeza** (fechar arquivo, liberar lock):

```go
f, _ := os.Open("arquivo.txt")
defer f.Close()   // vai fechar quando a função acabar, aconteça o que acontecer
```

Vários `defer` rodam em ordem **inversa** (pilha: último a entrar, primeiro a sair).

## Exercícios

1. Função `maiorMenor(nums ...int) (int, int)` que retorna o maior e o menor.
2. Função `dividir` que retorna erro quando divisor é zero. Teste os dois casos.
3. Crie um closure `gerador de IDs` que retorna 1, 2, 3... a cada chamada.
4. Coloque 3 `defer fmt.Println(...)` seguidos e veja a ordem de saída.
