package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

type Produto struct {
	ID    int      `json:"id"`
	Nome  string   `json:"nome"`
	Preco float64  `json:"preco"`
	Tags  []string `json:"tags,omitempty"`
	Custo float64  `json:"-"` // nunca vai para o JSON
}

func main() {
	// Usa uma pasta temporária para não sujar o projeto
	dir, err := os.MkdirTemp("", "aula15")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// --- Escrever e ler texto ---
	txt := filepath.Join(dir, "nota.txt")
	conteudo := "primeira linha\nsegunda linha\nterceira linha\n"
	if err := os.WriteFile(txt, []byte(conteudo), 0644); err != nil {
		log.Fatal(err)
	}

	f, err := os.Open(txt)
	if err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(f)
	n := 1
	for scanner.Scan() {
		fmt.Printf("%d: %s\n", n, scanner.Text())
		n++
	}
	f.Close()

	// --- Struct -> JSON ---
	produtos := []Produto{
		{ID: 1, Nome: "Café", Preco: 12.5, Tags: []string{"bebida"}, Custo: 5},
		{ID: 2, Nome: "Pão", Preco: 0.8},
	}
	b, err := json.MarshalIndent(produtos, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(b))

	arqJSON := filepath.Join(dir, "produtos.json")
	if err := os.WriteFile(arqJSON, b, 0644); err != nil {
		log.Fatal(err)
	}

	// --- JSON -> Struct ---
	dados, err := os.ReadFile(arqJSON)
	if err != nil {
		log.Fatal(err)
	}
	var lidos []Produto
	if err := json.Unmarshal(dados, &lidos); err != nil {
		log.Fatal(err)
	}
	total := 0.0
	for _, p := range lidos {
		total += p.Preco
	}
	fmt.Printf("lidos %d produtos, total R$ %.2f\n", len(lidos), total)

	// --- JSON desconhecido ---
	var m map[string]any
	_ = json.Unmarshal([]byte(`{"nome":"Ana","idade":30,"ativo":true}`), &m)
	for k, v := range m {
		fmt.Printf("%s = %v (%T)\n", k, v, v)
	}
}
