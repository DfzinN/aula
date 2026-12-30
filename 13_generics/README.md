# 13 — Generics (tipos genéricos)

## O problema

Sem generics, para somar `[]int` e `[]float64` você escreveria duas funções iguais. Ou usaria `any` e perderia a segurança de tipos.

## A solução: parâmetro de tipo

```go
func Somar[T int | float64](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

Somar([]int{1, 2, 3})         // 6
Somar([]float64{1.5, 2.5})    // 4.0  — o Go deduz o T sozinho
```

`[T int | float64]` = "T pode ser int ou float64". Isso é uma **restrição** (constraint).

## Restrições prontas

| Restrição | Significa |
|-----------|-----------|
| `any` | qualquer tipo |
| `comparable` | tipos que aceitam `==` e `!=` (pode ser chave de map) |
| `cmp.Ordered` | tipos que aceitam `<` `>` (números e strings) |

```go
import "cmp"

func Maior[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}
```

## Criando sua restrição

```go
type Numero interface {
	~int | ~int64 | ~float64
}
```

O `~` significa "esse tipo **ou qualquer tipo baseado nele**". Ex.: `type Reais float64` também passa em `~float64`.

## Tipos genéricos (structs)

```go
type Pilha[T any] struct {
	itens []T
}

func (p *Pilha[T]) Empilhar(v T) { p.itens = append(p.itens, v) }

func (p *Pilha[T]) Desempilhar() (T, bool) {
	var zero T
	if len(p.itens) == 0 {
		return zero, false
	}
	v := p.itens[len(p.itens)-1]
	p.itens = p.itens[:len(p.itens)-1]
	return v, true
}

p := &Pilha[string]{}
p.Empilhar("a")
```

## Funções clássicas: Map, Filter

```go
func Filtrar[T any](s []T, f func(T) bool) []T { ... }
func Mapear[T, U any](s []T, f func(T) U) []U { ... }
```

## Quando usar

- ✅ Estruturas de dados (pilha, fila, cache) e utilitários de coleção.
- ❌ Não use "só porque dá". Se uma interface resolve, prefira interface.
- Antes de escrever, veja se já existe em `slices`, `maps` ou `cmp` — esses pacotes são genéricos.

## Exercícios

1. Escreva `Contem[T comparable](s []T, v T) bool`.
2. Escreva `Filtrar` e use para pegar só os números pares de um slice.
3. Escreva `Mapear` e converta `[]int` em `[]string`.
4. Crie uma `Fila[T]` genérica (primeiro a entrar, primeiro a sair).
