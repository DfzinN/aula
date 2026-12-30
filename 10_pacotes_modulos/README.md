# 10 — Pacotes e Módulos

## Pacote = uma pasta

- Todos os arquivos `.go` de **uma pasta** pertencem ao **mesmo pacote**.
- A primeira linha de cada arquivo diz o pacote: `package calculadora`.
- `package main` é especial: vira executável.

## Módulo = o projeto inteiro

Definido pelo arquivo `go.mod` na raiz:

```bash
go mod init github.com/seuusuario/meuprojeto
```

Este curso tem o `go.mod` com `module aulagolang`. Por isso, para importar a pasta `10_pacotes_modulos/calculadora`, usamos:

```go
import "aulagolang/10_pacotes_modulos/calculadora"
```

Regra: **caminho do import = nome do módulo + caminho da pasta**.

## Público x privado

Não existe `public`/`private`. A regra é a **primeira letra**:

```go
func Somar() {}     // Maiúscula → visível fora do pacote
func ajuda() {}     // minúscula → só dentro do pacote
type Config struct {
	Porta int        // público
	senha string     // privado
}
```

## Estrutura deste exemplo

```
10_pacotes_modulos/
├── main.go               ← package main, importa a calculadora
└── calculadora/
    └── calculadora.go    ← package calculadora
```

Rode: `go run ./10_pacotes_modulos`

## Usando pacotes de terceiros

```bash
go get github.com/google/uuid        # baixa e adiciona no go.mod
```

```go
import "github.com/google/uuid"
id := uuid.New()
```

- `go.mod` → lista as dependências e versões
- `go.sum` → hashes para garantir que ninguém alterou o código baixado
- `go mod tidy` → adiciona o que falta e remove o que não é usado

Procure pacotes em: https://pkg.go.dev

## Função init

Roda automaticamente quando o pacote é carregado, antes do `main`. Use pouco.

```go
func init() { fmt.Println("carregando...") }
```

## Estrutura comum de projetos reais

```
meuprojeto/
├── go.mod
├── cmd/
│   └── api/main.go        ← executáveis
├── internal/              ← código que SÓ este módulo pode importar
│   ├── usuario/
│   └── banco/
└── pkg/                   ← (opcional) código que outros podem importar
```

A pasta `internal` é especial: o Go **proíbe** outros módulos de importá-la.

**Dica:** comece simples (tudo no `main`), e separe em pacotes quando crescer. Não crie 10 pastas para um projeto de 200 linhas.

## Exercícios

1. Adicione `Multiplicar` e `Dividir` (com erro) ao pacote `calculadora` e use no `main`.
2. Crie uma função minúscula no pacote e tente chamar do `main`. Leia o erro.
3. Crie um pacote novo `10_pacotes_modulos/texto` com uma função `Inverter(s string) string`.
4. Em outra pasta fora deste curso, crie um projeto do zero com `go mod init` e use `github.com/google/uuid`.
