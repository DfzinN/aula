package main

import "fmt"

type Pessoa struct {
	Nome  string
	Idade int
}

func dobrar(n int)     { n = n * 2 }   // cópia
func dobrarP(n *int)   { *n = *n * 2 } // ponteiro
func trocar(a, b *int) { *a, *b = *b, *a }

func renomear(p *Pessoa, nome string) {
	p.Nome = nome // o Go faz (*p).Nome automaticamente
}

func adicionarNoMap(m map[string]int) {
	m["novo"] = 1 // map já é referência
}

func adicionarNoSlice(s []int) {
	s = append(s, 99) // NÃO aparece fora: append pode criar outro array
	_ = s
}

func adicionarNoSliceCerto(s []int) []int {
	return append(s, 99)
}

func main() {
	x := 10
	p := &x
	fmt.Println("endereço:", p, "valor:", *p)
	*p = 20
	fmt.Println("x agora:", x)

	y := 5
	dobrar(y)
	fmt.Println("dobrar (cópia):", y)
	dobrarP(&y)
	fmt.Println("dobrarP (ponteiro):", y)

	a, b := 1, 2
	trocar(&a, &b)
	fmt.Println("trocados:", a, b)

	pessoa := &Pessoa{Nome: "Ana", Idade: 30}
	renomear(pessoa, "Bia")
	fmt.Printf("%+v\n", *pessoa)

	m := map[string]int{}
	adicionarNoMap(m)
	fmt.Println("map:", m)

	s := []int{1, 2}
	adicionarNoSlice(s)
	fmt.Println("slice (errado):", s)
	s = adicionarNoSliceCerto(s)
	fmt.Println("slice (certo):", s)

	var nada *int
	if nada == nil {
		fmt.Println("ponteiro nil — não pode usar *nada")
	}
}
