package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestAdicionarEConcluir(t *testing.T) {
	l := &Lista{}

	t1, err := l.Adicionar("estudar")
	if err != nil {
		t.Fatal(err)
	}
	if t1.ID != 1 {
		t.Errorf("ID = %d; queria 1", t1.ID)
	}

	if err := l.Concluir(1); err != nil {
		t.Fatal(err)
	}
	if !l.Tarefas[0].Concluida {
		t.Error("tarefa deveria estar concluída")
	}
}

func TestTituloVazio(t *testing.T) {
	l := &Lista{}
	if _, err := l.Adicionar(""); err == nil {
		t.Error("esperava erro para título vazio")
	}
}

func TestRemoverInexistente(t *testing.T) {
	l := &Lista{}
	err := l.Remover(42)
	if !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("esperava ErrNaoEncontrada, veio %v", err)
	}
}

func TestSalvarECarregar(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "teste.json")

	l := &Lista{}
	l.Adicionar("a")
	l.Adicionar("b")
	if err := l.Salvar(caminho); err != nil {
		t.Fatal(err)
	}

	lida, err := Carregar(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if len(lida.Tarefas) != 2 || lida.ProxID != 2 {
		t.Errorf("lido errado: %+v", lida)
	}
}
