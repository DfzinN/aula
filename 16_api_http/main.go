package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

type Tarefa struct {
	ID        int    `json:"id"`
	Titulo    string `json:"titulo"`
	Concluida bool   `json:"concluida"`
}

// Armazenamento em memória, protegido por Mutex
// (cada request roda numa goroutine diferente).
type Store struct {
	mu      sync.Mutex
	tarefas []Tarefa
	proxID  int
}

func (s *Store) Listar() []Tarefa {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.tarefas)
}

func (s *Store) Criar(titulo string) Tarefa {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proxID++
	t := Tarefa{ID: s.proxID, Titulo: titulo}
	s.tarefas = append(s.tarefas, t)
	return t
}

func (s *Store) indice(id int) int {
	return slices.IndexFunc(s.tarefas, func(t Tarefa) bool { return t.ID == id })
}

func (s *Store) Buscar(id int) (Tarefa, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indice(id)
	if i < 0 {
		return Tarefa{}, false
	}
	return s.tarefas[i], true
}

func (s *Store) Concluir(id int) (Tarefa, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indice(id)
	if i < 0 {
		return Tarefa{}, false
	}
	s.tarefas[i].Concluida = true
	return s.tarefas[i], true
}

func (s *Store) Apagar(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indice(id)
	if i < 0 {
		return false
	}
	s.tarefas = slices.Delete(s.tarefas, i, i+1)
	return true
}

// --- helpers ---

func responderJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func lerID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil
}

// --- middleware ---

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(inicio))
	})
}

func main() {
	store := &Store{}
	store.Criar("Aprender Go")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /tarefas", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, store.Listar())
	})

	mux.HandleFunc("POST /tarefas", func(w http.ResponseWriter, r *http.Request) {
		var entrada struct {
			Titulo string `json:"titulo"`
		}
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			http.Error(w, "json inválido", http.StatusBadRequest)
			return
		}
		responderJSON(w, http.StatusCreated, store.Criar(entrada.Titulo))
	})

	mux.HandleFunc("GET /tarefas/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := lerID(r)
		if !ok {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}
		t, ok := store.Buscar(id)
		if !ok {
			http.Error(w, "tarefa não encontrada", http.StatusNotFound)
			return
		}
		responderJSON(w, http.StatusOK, t)
	})

	mux.HandleFunc("PATCH /tarefas/{id}/concluir", func(w http.ResponseWriter, r *http.Request) {
		id, ok := lerID(r)
		if !ok {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}
		t, ok := store.Concluir(id)
		if !ok {
			http.Error(w, "tarefa não encontrada", http.StatusNotFound)
			return
		}
		responderJSON(w, http.StatusOK, t)
	})

	mux.HandleFunc("DELETE /tarefas/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := lerID(r)
		if !ok {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}
		if !store.Apagar(id) {
			http.Error(w, "tarefa não encontrada", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	log.Println("servidor em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", logger(mux)))
}
