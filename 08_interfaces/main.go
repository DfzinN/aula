package main

import (
	"fmt"
	"math"
)

type Forma interface {
	Area() float64
	Perimetro() float64
}

type Retangulo struct{ L, A float64 }

func (r Retangulo) Area() float64      { return r.L * r.A }
func (r Retangulo) Perimetro() float64 { return 2 * (r.L + r.A) }

type Circulo struct{ Raio float64 }

func (c Circulo) Area() float64      { return math.Pi * c.Raio * c.Raio }
func (c Circulo) Perimetro() float64 { return 2 * math.Pi * c.Raio }

// Implementando fmt.Stringer
func (c Circulo) String() string { return fmt.Sprintf("Círculo(raio=%.1f)", c.Raio) }

func descrever(v any) {
	switch x := v.(type) {
	case int:
		fmt.Println("inteiro:", x)
	case string:
		fmt.Println("string de tamanho", len(x))
	case Forma:
		fmt.Printf("uma forma com área %.2f\n", x.Area())
	default:
		fmt.Printf("tipo desconhecido: %T\n", x)
	}
}

func main() {
	formas := []Forma{
		Retangulo{L: 3, A: 4},
		Circulo{Raio: 1},
	}

	total := 0.0
	for _, f := range formas {
		fmt.Printf("%v → área %.2f, perímetro %.2f\n", f, f.Area(), f.Perimetro())
		total += f.Area()
	}
	fmt.Printf("área total: %.2f\n", total)

	// Type assertion
	var f Forma = Circulo{Raio: 2}
	if c, ok := f.(Circulo); ok {
		fmt.Println("é um círculo de raio", c.Raio)
	}

	// Type switch
	descrever(42)
	descrever("olá")
	descrever(Retangulo{1, 2})
	descrever(3.14)
}
