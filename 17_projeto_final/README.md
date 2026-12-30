# 17 — Projeto final: gerenciador de tarefas no terminal

Um programa de linha de comando que junta quase tudo do curso:

| Conceito | Onde aparece |
|----------|--------------|
| Structs e métodos | `Tarefa`, `Lista` |
| Slices | lista de tarefas |
| Erros personalizados | `ErrNaoEncontrada` + `errors.Is` |
| Ponteiros | métodos com `*Lista` |
| Arquivos + JSON | salva em `tarefas.json` |
| Pacote `os` | argumentos da linha de comando |
| switch | escolher o comando |
| Testes | `tarefas_test.go` |

## Como usar

```bash
go run ./17_projeto_final add "Estudar interfaces"
go run ./17_projeto_final add "Fazer exercícios da aula 05"
go run ./17_projeto_final list
go run ./17_projeto_final done 1
go run ./17_projeto_final rm 2
go run ./17_projeto_final list
```

As tarefas ficam salvas em `tarefas.json` na pasta onde você rodou o comando.

Gerar o executável e usar como um programa de verdade:

```bash
go build -o tarefas ./17_projeto_final
./tarefas list
```

Rodar os testes:

```bash
go test -v ./17_projeto_final
```

## Arquivos

- `tarefas.go` → regras de negócio (a `Lista` e suas operações) — **sem** nada de terminal
- `main.go` → lê os argumentos, chama a `Lista`, imprime
- `tarefas_test.go` → testes da `Lista`

Separar a **lógica** (tarefas.go) da **interface** (main.go) é o que permite testar facilmente. Amanhã você pode trocar o terminal por uma API HTTP (aula 16) sem mexer na lógica.

## Desafios para evoluir o projeto

1. Comando `edit <id> "novo título"`.
2. Campo `CriadaEm time.Time` e mostrar a data no `list`.
3. Comando `list --pendentes` mostrando só as não concluídas.
4. Prioridade (alta/média/baixa) e ordenar o `list` por prioridade.
5. Transformar em API HTTP reaproveitando `tarefas.go`.
6. Trocar o JSON por SQLite usando `database/sql`.

Parabéns por chegar até aqui! 🎉 Depois disso, o melhor jeito de evoluir é **construir projetos seus**.
