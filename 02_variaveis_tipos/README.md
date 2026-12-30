# 02 — Variáveis, constantes e tipos

## Declarando variáveis

```go
var nome string = "Ana"   // forma completa
var idade = 30            // o Go deduz o tipo (int)
cidade := "Recife"        // forma curta — a mais usada (só dentro de funções)

var a, b int = 1, 2       // várias de uma vez
x, y := 10, "texto"
```

**Regra prática:** use `:=` dentro de funções. Use `var` quando quiser o valor zero ou fora de funções.

## Valor zero

Variável declarada sem valor **não fica "lixo"** nem `null`. Ela recebe o valor zero do tipo:

| Tipo | Valor zero |
|------|-----------|
| `int`, `float64` | `0` |
| `string` | `""` (vazia) |
| `bool` | `false` |
| ponteiro, slice, map, interface, func, channel | `nil` |

```go
var contador int  // 0
var ativo bool    // false
```

## Tipos básicos

| Tipo | Exemplo | Observação |
|------|---------|-----------|
| `int` | `42` | inteiro (64 bits na maioria das máquinas) |
| `int8/16/32/64` | | inteiros com tamanho fixo |
| `uint` | `42` | sem sinal (só positivo) |
| `float64` | `3.14` | decimal — use este por padrão |
| `string` | `"oi"` | texto, imutável |
| `bool` | `true` | |
| `byte` | `'a'` | apelido de `uint8` |
| `rune` | `'ç'` | apelido de `int32`, representa 1 caractere Unicode |

## Conversão de tipos

Go **não converte sozinho**. Você precisa ser explícito:

```go
i := 10
f := float64(i)       // int -> float64
j := int(3.99)        // float -> int (corta: vira 3)

// string <-> número usa o pacote strconv
s := strconv.Itoa(42)            // int -> "42"
n, err := strconv.Atoi("123")    // "123" -> 123 (pode dar erro!)
```

⚠️ `string(65)` **não** dá `"65"`, dá `"A"` (código do caractere). Use `strconv.Itoa`.

## Constantes

```go
const Pi = 3.14159
const (
	StatusAtivo   = 1
	StatusInativo = 0
)
```

### iota — contador automático para constantes

```go
const (
	Domingo = iota // 0
	Segunda        // 1
	Terca          // 2
)
```

## Strings

```go
s := "Olá"
len(s)          // 4 !!! len conta BYTES, e "á" ocupa 2 bytes
len([]rune(s))  // 3 — conta caracteres de verdade

multi := `texto
em várias linhas` // crase = string crua, sem escapes

junta := "a" + "b"
```

Pacote `strings` tem tudo que você precisa: `strings.ToUpper`, `strings.Contains`, `strings.Split`, `strings.Replace`, `strings.TrimSpace`...

## Escopo

Variável declarada dentro de `{ }` só existe ali dentro.

## Exercícios

1. Declare variáveis para nome, altura (float) e se é estudante (bool). Imprima com `%T` o tipo de cada uma.
2. Converta a string `"2026"` para int, some 1 e imprima.
3. Crie constantes com `iota` para os meses do ano.
4. Conte quantos caracteres tem `"programação"` com `len` e com `[]rune`. Por que dá diferente?
