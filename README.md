# 🐹 Aprenda Go (Golang) — do zero ao avançado

Material de estudo de Go **em português**, direto ao ponto, sem enrolação.
Cada pasta é uma aula com explicação curta + código que roda + exercícios.

![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)
![Idioma](https://img.shields.io/badge/idioma-português-green)

---

## 📚 Aulas

Clique no nome da aula para abrir a explicação.

### 🟢 Iniciante

| # | Aula | O que você aprende |
|---|------|--------------------|
| 01 | [Introdução](01_intro/) | O que é Go, primeiro programa, `fmt.Printf` |
| 02 | [Variáveis e tipos](02_variaveis_tipos/) | `var`, `:=`, constantes, `iota`, conversões, strings |
| 03 | [Controle de fluxo](03_controle_de_fluxo/) | `if`, `for` (o único laço), `switch` |
| 04 | [Funções](04_funcoes/) | Múltiplos retornos, variádicas, closures, `defer` |
| 05 | [Arrays, slices e maps](05_arrays_slices_maps/) | Listas e dicionários, pacote `slices` |

### 🟡 Intermediário

| # | Aula | O que você aprende |
|---|------|--------------------|
| 06 | [Structs e métodos](06_structs_metodos/) | O "orientado a objetos" do Go, composição |
| 07 | [Ponteiros](07_ponteiros/) | `&` e `*` sem medo, quando usar |
| 08 | [Interfaces](08_interfaces/) | Polimorfismo, `any`, type switch |
| 09 | [Erros](09_erros/) | `error`, `errors.Is/As`, `panic` e `recover` |
| 10 | [Pacotes e módulos](10_pacotes_modulos/) | Organizar código, `go mod`, público x privado |

### 🔴 Avançado

| # | Aula | O que você aprende |
|---|------|--------------------|
| 11 | [Goroutines e channels](11_goroutines_channels/) | Concorrência, worker pool |
| 12 | [Concorrência avançada](12_concorrencia_avancada/) | `select`, `WaitGroup`, `Mutex`, `context` |
| 13 | [Generics](13_generics/) | Funções e tipos genéricos |
| 14 | [Testes](14_testes/) | `go test`, table-driven tests, benchmarks |
| 15 | [Arquivos e JSON](15_arquivos_json/) | Ler/escrever arquivos, `encoding/json` |
| 16 | [API HTTP](16_api_http/) | API REST só com a biblioteca padrão |

### 🏆 Projeto

| # | Aula | O que você aprende |
|---|------|--------------------|
| 17 | [Projeto final](17_projeto_final/) | Gerenciador de tarefas no terminal juntando tudo |

---

## 🚀 Como usar

### 1. Instale o Go

Baixe em **https://go.dev/dl** e confira:

```bash
go version
```

### 2. Baixe este repositório

```bash
git clone https://github.com/SEU_USUARIO/SEU_REPOSITORIO.git
cd SEU_REPOSITORIO
```

### 3. Rode os exemplos

Sempre a partir da **pasta raiz** (onde está o `go.mod`):

```bash
go run ./01_intro
go run ./02_variaveis_tipos
# ...e assim por diante
```

Rodar os testes:

```bash
go test ./...
```

> 💡 Sem Go instalado? Cole o código de qualquer `main.go` em **https://go.dev/play** e rode no navegador.

---

## 📁 Estrutura de cada aula

```
02_variaveis_tipos/
├── README.md   ← explicação (leia primeiro)
└── main.go     ← exemplo comentado (rode e modifique)
```

No fim de cada `README.md` tem **exercícios**. Faça antes de avançar.

---

## 🧠 Dicas de estudo

1. **Digite o código, não copie.** A mão aprende junto com a cabeça.
2. **Quebre o código de propósito.** Apague uma linha, leia o erro, entenda.
3. **Faça os exercícios.** Ler sem praticar = esquecer em 2 dias.
4. **Uma aula por vez.** Só avance quando conseguir explicar a anterior.

---

## 🛠️ Comandos essenciais

| Comando | O que faz |
|---------|-----------|
| `go run ./pasta` | Compila e executa na hora |
| `go build` | Gera o executável |
| `go mod init nome` | Cria um projeto (módulo) |
| `go mod tidy` | Baixa/limpa dependências |
| `go fmt ./...` | Formata o código no padrão oficial |
| `go vet ./...` | Procura erros comuns |
| `go test ./...` | Roda os testes |
| `go doc fmt.Println` | Mostra a documentação de algo |

---

## 💻 VS Code

A pasta `.vscode/` já vem configurada. Ao abrir o projeto, o VS Code sugere instalar:

- **Go** (`golang.go`): autocomplete, erros, formatação ao salvar
- **Code Spell Checker** + **Brazilian Portuguese**: corretor que entende português, então não marca as palavras em português como erro

---

## 🔗 Links úteis

- Documentação oficial: https://go.dev/doc
- Tour interativo: https://go.dev/tour
- Biblioteca padrão: https://pkg.go.dev/std
- Go by Example: https://gobyexample.com
- Playground: https://go.dev/play
# aula
