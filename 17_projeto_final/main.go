package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const arquivo = "tarefas.json"

const ajuda = `uso:
  add "título"   adiciona uma tarefa
  list           lista as tarefas
  done <id>      marca como concluída
  rm <id>        remove`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Println(ajuda)
		return nil
	}

	lista, err := Carregar(arquivo)
	if err != nil {
		return err
	}

	switch args[0] {
	case "add":
		t, err := lista.Adicionar(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		fmt.Printf("adicionada #%d: %s\n", t.ID, t.Titulo)

	case "list":
		if len(lista.Tarefas) == 0 {
			fmt.Println("nenhuma tarefa 🎉")
		}
		for _, t := range lista.Tarefas {
			marca := "[ ]"
			if t.Concluida {
				marca = "[x]"
			}
			fmt.Printf("%s #%d %s\n", marca, t.ID, t.Titulo)
		}
		return nil // nada mudou, não precisa salvar

	case "done", "rm":
		if len(args) < 2 {
			return fmt.Errorf("informe o id: %s <id>", args[0])
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("id inválido: %q", args[1])
		}
		if args[0] == "done" {
			err = lista.Concluir(id)
		} else {
			err = lista.Remover(id)
		}
		if err != nil {
			return err
		}
		fmt.Println("ok")

	default:
		return fmt.Errorf("comando desconhecido %q\n%s", args[0], ajuda)
	}

	return lista.Salvar(arquivo)
}
