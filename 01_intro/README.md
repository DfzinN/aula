# 01 — Introdução

## O que é Go?

Linguagem criada pelo Google em 2009. Objetivos:

- **Simples**: poucas palavras-chave (25), fácil de ler.
- **Rápida**: compila para código de máquina (não precisa de interpretador).
- **Concorrência fácil**: rodar várias coisas ao mesmo tempo é nativo (goroutines).
- **Um binário só**: `go build` gera um executável que roda sem instalar nada.

Usado em: Docker, Kubernetes, APIs, ferramentas de linha de comando, microsserviços.

## Instalação

Já está instalado nessa máquina. Para conferir:

```bash
go version
```

(Em outra máquina: baixe em https://go.dev/dl)

## Anatomia do primeiro programa

```go
package main          // 1. todo arquivo pertence a um pacote. "main" = executável

import "fmt"          // 2. importa o pacote fmt (formatação/impressão)

func main() {         // 3. main() é onde o programa começa
	fmt.Println("Olá mundo")
}
```

Regras que você precisa saber já:

- `package main` + `func main()` = programa executável.
- Chaves `{` **sempre na mesma linha** (o Go reclama se não for).
- Não precisa de `;` no fim da linha.
- **Import não usado = erro de compilação.** Variável não usada também. O Go é rígido para manter o código limpo.
- Nome com letra **Maiúscula** = público (exportado). `fmt.Println` é público. Minúscula = privado ao pacote.

## Rodando

```bash
go run ./01_intro        # compila e roda
go build -o hello ./01_intro && ./hello   # gera executável
```

## Formas de imprimir

```go
fmt.Println("a", 1, true)       // imprime com espaço e quebra linha
fmt.Print("sem quebra")         // não quebra linha
fmt.Printf("Nome: %s Idade: %d\n", "Ana", 30) // formatado
```

Verbos mais usados no `Printf`:

| Verbo | Uso |
|-------|-----|
| `%v` | qualquer valor (padrão) |
| `%+v` | struct com nomes dos campos |
| `%T` | o tipo da variável |
| `%d` | inteiro |
| `%f` / `%.2f` | decimal / com 2 casas |
| `%s` | string |
| `%q` | string com aspas |
| `%t` | bool |

`fmt.Sprintf(...)` faz o mesmo, mas **retorna** a string em vez de imprimir.

## Exercícios

1. Mude o programa para imprimir seu nome e idade usando `Printf`.
2. Remova o `import "fmt"` e rode. Leia o erro.
3. Coloque a `{` do `main` na linha de baixo. Leia o erro.
4. Rode `go build` e execute o binário gerado.
