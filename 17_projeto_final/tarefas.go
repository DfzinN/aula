package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
)

var ErrNaoEncontrada = errors.New("tarefa não encontrada")

type Tarefa struct {
	ID        int    `json:"id"`
	Titulo    string `json:"titulo"`
	Concluida bool   `json:"concluida"`
}

type Lista struct {
	Tarefas []Tarefa `json:"tarefas"`
	ProxID  int      `json:"prox_id"`
}

func (l *Lista) Adicionar(titulo string) (Tarefa, error) {
	if titulo == "" {
		return Tarefa{}, errors.New("título não pode ser vazio")
	}
	l.ProxID++
	t := Tarefa{ID: l.ProxID, Titulo: titulo}
	l.Tarefas = append(l.Tarefas, t)
	return t, nil
}

func (l *Lista) indice(id int) (int, error) {
	i := slices.IndexFunc(l.Tarefas, func(t Tarefa) bool { return t.ID == id })
	if i < 0 {
		return -1, fmt.Errorf("id %d: %w", id, ErrNaoEncontrada)
	}
	return i, nil
}

func (l *Lista) Concluir(id int) error {
	i, err := l.indice(id)
	if err != nil {
		return err
	}
	l.Tarefas[i].Concluida = true
	return nil
}

func (l *Lista) Remover(id int) error {
	i, err := l.indice(id)
	if err != nil {
		return err
	}
	l.Tarefas = slices.Delete(l.Tarefas, i, i+1)
	return nil
}

// Carregar lê a lista do arquivo. Se o arquivo não existe, começa vazia.
func Carregar(caminho string) (*Lista, error) {
	dados, err := os.ReadFile(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return &Lista{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler %s: %w", caminho, err)
	}
	var l Lista
	if err := json.Unmarshal(dados, &l); err != nil {
		return nil, fmt.Errorf("arquivo %s corrompido: %w", caminho, err)
	}
	return &l, nil
}

func (l *Lista) Salvar(caminho string) error {
	dados, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(caminho, dados, 0644)
}
