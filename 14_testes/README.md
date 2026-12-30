# 14 — Testes

Go já vem com tudo para testes. Sem instalar framework.

## Regras

1. Arquivo de teste termina em `_test.go` (ex.: `matematica_test.go`).
2. Fica **na mesma pasta** do código testado.
3. Função começa com `Test` e recebe `t *testing.T`.

```go
func TestSomar(t *testing.T) {
	got := Somar(2, 3)
	want := 5
	if got != want {
		t.Errorf("Somar(2, 3) = %d; queria %d", got, want)
	}
}
```

Rodar:

```bash
go test ./14_testes/...          # roda tudo
go test -v ./14_testes/...       # mostra cada teste
go test -run TestSomar ./14_testes/...   # só os que batem com o nome
go test -cover ./14_testes/...   # % do código coberto por testes
```

- `t.Errorf` → marca falha e **continua** o teste
- `t.Fatalf` → marca falha e **para** o teste

## Table-driven tests (o padrão do Go)

Uma tabela de casos + um laço. Adicionar caso novo = adicionar uma linha:

```go
func TestEhPar(t *testing.T) {
	casos := []struct {
		nome string
		n    int
		want bool
	}{
		{"zero", 0, true},
		{"positivo par", 4, true},
		{"ímpar", 7, false},
		{"negativo", -2, true},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {   // subteste com nome
			if got := EhPar(c.n); got != c.want {
				t.Errorf("EhPar(%d) = %v; queria %v", c.n, got, c.want)
			}
		})
	}
}
```

## Benchmarks — medir desempenho

```go
func BenchmarkFibonacci(b *testing.B) {
	for b.Loop() {            // Go 1.24+
		Fibonacci(20)
	}
}
```

```bash
go test -bench=. ./14_testes/...
```

## Example — teste que vira documentação

```go
func ExampleSomar() {
	fmt.Println(Somar(1, 2))
	// Output: 3
}
```

O Go roda e confere se a saída bate com o comentário `// Output:`.

## Testando código que usa dependências

Use **interfaces** (aula 08). Ex.: seu serviço depende de `type Repositorio interface { Buscar(id int) (Usuario, error) }`. No teste você passa um repositório falso em memória. Sem banco real.

## Dicas

- `t.Helper()` em funções auxiliares → o erro aponta a linha certa.
- `t.TempDir()` → pasta temporária apagada no fim do teste.
- `go test -race` → testes + detector de race condition.

## Exercícios

1. Rode `go test -v -cover ./14_testes/...` e veja a cobertura.
2. Adicione uma função `Fatorial(n int) int` em `matematica.go` e escreva um table-driven test para ela.
3. Quebre a função `Somar` de propósito e veja o teste falhar.
4. Escreva um benchmark comparando Fibonacci recursivo x iterativo.
