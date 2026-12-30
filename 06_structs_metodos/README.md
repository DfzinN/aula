# 06 — Structs e Métodos

Go **não tem classes**. Tem `struct` (dados) + métodos (funções ligadas a um tipo). Na prática dá no mesmo, só que mais simples.

## Struct — agrupa dados

```go
type Pessoa struct {
	Nome  string
	Idade int
}

p1 := Pessoa{Nome: "Ana", Idade: 30}   // ✅ recomendado: com nomes
p2 := Pessoa{"João", 25}               // funciona, mas frágil
var p3 Pessoa                          // valor zero: {"" 0}

p1.Idade = 31                          // acessa com ponto
fmt.Printf("%+v\n", p1)                // {Nome:Ana Idade:31}
```

## Métodos

Um método é uma função com um **receptor** (o "dono") antes do nome:

```go
func (p Pessoa) Saudacao() string {
	return "Oi, eu sou " + p.Nome
}

p1.Saudacao()
```

### Receptor valor vs. ponteiro (IMPORTANTE)

```go
func (p Pessoa) Aniversario1()  { p.Idade++ }  // recebe uma CÓPIA → não altera o original
func (p *Pessoa) Aniversario2() { p.Idade++ }  // recebe o ENDEREÇO → altera o original
```

**Regra simples:**
- O método **modifica** a struct? → use `*Pessoa` (ponteiro).
- Struct grande? → use ponteiro (evita copiar).
- Na dúvida → ponteiro. E seja consistente: se um método usa ponteiro, faça todos usarem.

(Ponteiros são explicados na aula 07.)

## "Construtor"

Go não tem construtor. A convenção é uma função `NewTipo`:

```go
func NewPessoa(nome string, idade int) *Pessoa {
	return &Pessoa{Nome: nome, Idade: idade}
}
```

## Composição (embedding) em vez de herança

Go não tem herança. Você "embute" uma struct dentro da outra e ganha os campos e métodos dela:

```go
type Animal struct{ Nome string }
func (a Animal) Falar() string { return a.Nome + " faz um som" }

type Cachorro struct {
	Animal        // embutido (sem nome do campo)
	Raca string
}

c := Cachorro{Animal: Animal{Nome: "Rex"}, Raca: "Vira-lata"}
c.Nome      // acessa direto, como se fosse do Cachorro
c.Falar()   // método "promovido"
```

## Tags de struct (vai usar com JSON)

```go
type Usuario struct {
	Nome  string `json:"nome"`
	Senha string `json:"-"`    // ignorado no JSON
}
```

## Struct anônima (uso rápido)

```go
ponto := struct{ X, Y int }{1, 2}
```

## Exercícios

1. Crie `type Retangulo struct{Largura, Altura float64}` com métodos `Area()` e `Perimetro()`.
2. Crie `type Conta struct{Titular string; Saldo float64}` com métodos `Depositar(v)` e `Sacar(v) error` (erro se saldo insuficiente). Use receptor ponteiro.
3. Teste o que acontece se `Depositar` usar receptor valor em vez de ponteiro.
4. Crie `Funcionario` que embute `Pessoa` e adiciona `Salario`.
