# 07 — Ponteiros (sem medo)

## A ideia em uma frase

Um ponteiro é uma variável que guarda o **endereço** de outra variável na memória, em vez do valor.

Analogia: o valor é a **casa**; o ponteiro é o **endereço da casa** escrito num papel. Com o endereço, você vai lá e muda os móveis.

## Os dois operadores

| Operador | Lê-se | Faz |
|----------|-------|-----|
| `&x` | "endereço de x" | pega o endereço |
| `*p` | "valor apontado por p" | vai até o endereço e lê/escreve |

```go
x := 10
p := &x          // p é do tipo *int (ponteiro para int)

fmt.Println(p)   // 0xc000012345 (um endereço)
fmt.Println(*p)  // 10

*p = 20          // muda o valor LÁ no endereço
fmt.Println(x)   // 20 ← x mudou!
```

## Por que isso importa? Go passa TUDO por cópia

```go
func dobrar(n int) { n = n * 2 }   // recebe cópia
x := 5
dobrar(x)
fmt.Println(x) // 5 — não mudou

func dobrarP(n *int) { *n = *n * 2 } // recebe endereço
dobrarP(&x)
fmt.Println(x) // 10 — mudou!
```

## Quando usar ponteiro

1. A função precisa **modificar** o valor recebido.
2. A struct é **grande** e você não quer copiar.
3. Você precisa representar "**sem valor**" (`nil`).

## Quando NÃO precisa

- **Slices, maps e channels** já se comportam como referência. Passar um map para uma função e alterar dentro → altera o original. Não precisa de `*map`.
  (Exceção: `append` num slice dentro da função não aparece fora, a menos que você retorne o slice novo.)
- Tipos pequenos (int, bool) que você só lê.

## nil — ponteiro que não aponta pra nada

```go
var p *int        // nil
fmt.Println(*p)   // 💥 PANIC: nil pointer dereference
```

Sempre verifique antes se pode ser nil: `if p != nil { ... }`

## Ponteiro para struct — o Go facilita

```go
pessoa := &Pessoa{Nome: "Ana"}
pessoa.Nome = "Bia"   // não precisa escrever (*pessoa).Nome — o Go faz sozinho
```

## new

```go
p := new(int)  // cria um int com valor 0 e retorna o ponteiro
*p = 5
```

Na prática, `&Tipo{}` é mais usado que `new`.

## Go NÃO tem aritmética de ponteiros

Diferente de C, você não faz `p++` para andar na memória. Isso torna ponteiros em Go **seguros** e simples.

## Exercícios

1. Escreva `func trocar(a, b *int)` que troca os valores de duas variáveis.
2. Escreva `func zerar(p *Pessoa)` que limpa nome e idade.
3. Crie uma função que recebe um map e adiciona uma chave. Confirme que mudou fora (sem ponteiro).
4. Crie uma função que faz `append` num slice recebido. Mudou fora? Por quê? Corrija retornando o slice.
