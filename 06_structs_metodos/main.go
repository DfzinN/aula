package main

import (
	"errors"
	"fmt"
)

type Pessoa struct {
	Nome  string
	Idade int
}

// Receptor valor: só lê
func (p Pessoa) Saudacao() string {
	return "Oi, eu sou " + p.Nome
}

// Receptor valor: altera a CÓPIA (não funciona como esperado)
func (p Pessoa) AniversarioErrado() {
	p.Idade++
}

// Receptor ponteiro: altera o original
func (p *Pessoa) Aniversario() {
	p.Idade++
}

// "Construtor"
func NewPessoa(nome string, idade int) *Pessoa {
	return &Pessoa{Nome: nome, Idade: idade}
}

// --- Exemplo de conta bancária ---
type Conta struct {
	Titular string
	Saldo   float64
}

func (c *Conta) Depositar(v float64) {
	c.Saldo += v
}

func (c *Conta) Sacar(v float64) error {
	if v > c.Saldo {
		return errors.New("saldo insuficiente")
	}
	c.Saldo -= v
	return nil
}

// --- Composição ---
type Animal struct{ Nome string }

func (a Animal) Falar() string { return a.Nome + " faz um som" }

type Cachorro struct {
	Animal
	Raca string
}

// Cachorro pode "sobrescrever" o método
func (c Cachorro) Latir() string { return c.Nome + " faz au au" }

func main() {
	p := Pessoa{Nome: "Ana", Idade: 30}
	fmt.Printf("%+v\n", p)
	fmt.Println(p.Saudacao())

	p.AniversarioErrado()
	fmt.Println("depois do AniversarioErrado:", p.Idade) // 30
	p.Aniversario()
	fmt.Println("depois do Aniversario:", p.Idade) // 31

	p2 := NewPessoa("João", 20)
	fmt.Println(p2.Saudacao())

	conta := &Conta{Titular: "Ana"}
	conta.Depositar(100)
	if err := conta.Sacar(150); err != nil {
		fmt.Println("erro:", err)
	}
	_ = conta.Sacar(40)
	fmt.Printf("saldo: %.2f\n", conta.Saldo)

	c := Cachorro{Animal: Animal{Nome: "Rex"}, Raca: "Vira-lata"}
	fmt.Println(c.Nome, "-", c.Raca)
	fmt.Println(c.Falar())
	fmt.Println(c.Latir())
}
