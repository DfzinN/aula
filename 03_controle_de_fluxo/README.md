# 03 — Controle de fluxo: if, for, switch

## if

Sem parênteses, chaves obrigatórias:

```go
if idade >= 18 {
	fmt.Println("maior")
} else if idade >= 12 {
	fmt.Println("adolescente")
} else {
	fmt.Println("criança")
}
```

### if com inicialização (muito usado!)

```go
if n, err := strconv.Atoi("42"); err == nil {
	fmt.Println(n) // n e err só existem dentro do if/else
}
```

## for — o ÚNICO laço do Go

Não existe `while` nem `do-while`. O `for` faz tudo:

```go
// 1. clássico
for i := 0; i < 5; i++ { }

// 2. estilo "while"
for x < 100 { x *= 2 }

// 3. infinito
for {
	if acabou { break }
}

// 4. range sobre número (Go 1.22+)
for i := range 5 { } // 0,1,2,3,4

// 5. range sobre coleções (slice, map, string)
for indice, valor := range []string{"a", "b"} { }
for _, valor := range lista { }   // ignora o índice
```

- `break` sai do laço
- `continue` pula para a próxima volta

## switch

Mais limpo que vários `if`. **Não precisa de `break`** — cada `case` para sozinho.

```go
switch dia {
case "sábado", "domingo":   // vários valores no mesmo case
	fmt.Println("fim de semana")
case "segunda":
	fmt.Println("começo")
default:
	fmt.Println("dia útil")
}
```

### switch sem variável (vira um if/else bonito)

```go
switch {
case nota >= 9:
	fmt.Println("A")
case nota >= 7:
	fmt.Println("B")
default:
	fmt.Println("C")
}
```

`fallthrough` força cair no próximo case (raro de usar).

## Exercícios

1. Imprima os números de 1 a 100. Múltiplos de 3: "Fizz", de 5: "Buzz", de ambos: "FizzBuzz".
2. Faça um laço estilo "while" que dobra um número até passar de 1000.
3. Use `switch` para converter um número (1-7) no nome do dia da semana.
4. Percorra a string `"golang"` com `range` e imprima cada letra e seu índice.
