# 08 — Interfaces

## A ideia

Interface = **lista de métodos**. Qualquer tipo que tenha esses métodos "é" daquela interface. **Automaticamente** — não precisa escrever `implements`.

> "Se anda como pato e grasna como pato, é um pato."

```go
type Forma interface {
	Area() float64
}

type Quadrado struct{ Lado float64 }
func (q Quadrado) Area() float64 { return q.Lado * q.Lado }

type Circulo struct{ Raio float64 }
func (c Circulo) Area() float64 { return 3.14 * c.Raio * c.Raio }

// Quadrado e Circulo SÃO Forma, porque têm Area()
func imprimirArea(f Forma) {
	fmt.Println(f.Area())
}

imprimirArea(Quadrado{2})
imprimirArea(Circulo{1})
```

## Por que isso é poderoso

Seu código depende do **comportamento**, não do tipo concreto. Ex.: uma função que salva dados pode receber uma interface `Armazenamento`; hoje é um arquivo, amanhã um banco, nos testes é um falso em memória. A função não muda.

## Interfaces famosas da biblioteca padrão

```go
type Stringer interface { String() string }   // fmt usa para imprimir
type error interface { Error() string }       // todo erro é isso
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }
```

Implemente `String()` no seu tipo e o `fmt.Println` passa a usá-lo:

```go
func (p Pessoa) String() string { return "Pessoa: " + p.Nome }
```

## Interface vazia: `any`

`any` (ou `interface{}`) aceita **qualquer** valor. Use com moderação — você perde a checagem de tipo.

```go
var qualquer any = 42
qualquer = "texto"
```

## Type assertion — "descobrir" o tipo real

```go
var v any = "olá"

s, ok := v.(string)   // ok = true se v for string
if ok { fmt.Println(s) }

n := v.(int)          // 💥 panic se não for int (sem o ok)
```

## Type switch

```go
switch x := v.(type) {
case int:
	fmt.Println("inteiro", x)
case string:
	fmt.Println("texto", x)
default:
	fmt.Println("outro tipo")
}
```

## Boas práticas

- **Interfaces pequenas** (1 a 3 métodos). `io.Reader` tem 1 só.
- Defina a interface **onde ela é usada**, não onde o tipo é criado.
- "Aceite interfaces, retorne structs."

## Exercícios

1. Crie a interface `Animal` com `Som() string`. Implemente em `Cachorro`, `Gato`, `Vaca`. Percorra um `[]Animal` imprimindo os sons.
2. Adicione `Perimetro()` à interface `Forma` e implemente nos dois tipos.
3. Implemente `String()` numa struct e veja a diferença no `fmt.Println`.
4. Faça uma função `descrever(v any)` usando type switch para int, string, bool e []int.
