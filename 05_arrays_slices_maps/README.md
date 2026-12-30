# 05 — Arrays, Slices e Maps

## Array — tamanho FIXO (quase não se usa direto)

```go
var notas [3]int            // [0 0 0]
cores := [3]string{"r", "g", "b"}
len(cores)                  // 3
```

O tamanho faz parte do tipo: `[3]int` e `[4]int` são tipos diferentes. Por isso, no dia a dia você usa **slices**.

## Slice — lista de tamanho VARIÁVEL (o que você vai usar sempre)

```go
nums := []int{1, 2, 3}      // sem número dentro do [] = slice
nums = append(nums, 4, 5)   // adiciona no fim (SEMPRE reatribua!)
nums[0]                     // 1
len(nums)                   // 5
```

### Criando com make

```go
s := make([]int, 0, 10)  // tamanho 0, capacidade 10 (reserva espaço)
```

- `len` = quantos elementos tem
- `cap` = quanto cabe antes de precisar realocar memória

### Fatiando (slicing)

```go
nums := []int{0, 1, 2, 3, 4}
nums[1:3]   // [1 2]     — do índice 1 até ANTES do 3
nums[:2]    // [0 1]
nums[2:]    // [2 3 4]
```

⚠️ **Pegadinha importante:** um sub-slice **compartilha a memória** com o original. Mudar um muda o outro:

```go
a := []int{1, 2, 3}
b := a[:2]
b[0] = 99
fmt.Println(a) // [99 2 3]  ← o "a" mudou também!
```

Para ter uma cópia independente: `c := slices.Clone(a)` ou `copy(destino, origem)`.

### Pacote slices (Go 1.21+) — economiza muito código

```go
import "slices"

slices.Contains(nums, 3)   // true/false
slices.Index(nums, 3)      // posição ou -1
slices.Sort(nums)          // ordena
slices.Max(nums)
slices.Reverse(nums)
```

### Remover um elemento do índice i

```go
nums = slices.Delete(nums, i, i+1)
```

## Map — chave → valor (dicionário / hash)

```go
idades := map[string]int{
	"Ana":  30,
	"João": 25,
}
idades["Maria"] = 22        // adiciona/atualiza
delete(idades, "João")      // remove
len(idades)

// Ler: o "comma ok" diz se a chave existe
idade, ok := idades["Pedro"]
if !ok {
	fmt.Println("Pedro não existe")  // idade seria 0 (valor zero)
}
```

### Criar map vazio

```go
m := make(map[string]int)   // ✅ pronto para usar
var m2 map[string]int       // ⚠️ nil — escrever nele dá PANIC
```

### Percorrer

```go
for chave, valor := range idades {
	fmt.Println(chave, valor)
}
```

⚠️ A ordem do `range` em map é **aleatória** de propósito. Se precisar ordenado, pegue as chaves, ordene com `slices.Sorted(maps.Keys(m))`, e percorra.

## Exercícios

1. Crie um slice de 5 notas, calcule a média.
2. Remova o terceiro elemento de um slice.
3. Conte quantas vezes cada palavra aparece na frase `"o gato e o rato e o cão"` usando map.
4. Demonstre a pegadinha do sub-slice e depois corrija com `slices.Clone`.
5. Imprima um map em ordem alfabética das chaves.
