package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	// --- Array ---
	cores := [3]string{"vermelho", "verde", "azul"}
	fmt.Println("array:", cores, "len:", len(cores))

	// --- Slice ---
	nums := []int{5, 2, 8}
	nums = append(nums, 1, 9)
	fmt.Println("slice:", nums, "len:", len(nums), "cap:", cap(nums))

	fmt.Println("nums[1:3] =", nums[1:3])

	// --- Pegadinha: sub-slice compartilha memória ---
	a := []int{1, 2, 3}
	b := a[:2]
	b[0] = 99
	fmt.Println("a mudou junto:", a)

	c := slices.Clone(a)
	c[0] = 0
	fmt.Println("clone independente:", a, c)

	// --- Pacote slices ---
	fmt.Println("contém 8?", slices.Contains(nums, 8))
	slices.Sort(nums)
	fmt.Println("ordenado:", nums, "max:", slices.Max(nums))
	nums = slices.Delete(nums, 0, 1) // remove índice 0
	fmt.Println("sem o primeiro:", nums)

	// --- Map ---
	idades := map[string]int{"Ana": 30, "João": 25}
	idades["Maria"] = 22
	delete(idades, "João")

	if idade, ok := idades["Ana"]; ok {
		fmt.Println("Ana tem", idade)
	}
	if _, ok := idades["Pedro"]; !ok {
		fmt.Println("Pedro não está no map")
	}

	// --- Contar palavras ---
	frase := "o gato e o rato e o cão"
	contagem := make(map[string]int)
	for p := range strings.FieldsSeq(frase) { // FieldsSeq: percorre sem criar um slice
		contagem[p]++
	}

	// --- Imprimir map ordenado pelas chaves ---
	for _, k := range slices.Sorted(maps.Keys(contagem)) {
		fmt.Printf("%s: %d\n", k, contagem[k])
	}
}
