package main

import (
	"fmt"
	"strconv"
	"time"
)

type Pessoa struct {
	Nome  string
	Idade int
}

func (p Pessoa) String() string {
	return p.Nome + " (" + strconv.Itoa(p.Idade) + " anos. Aula de GO FSC)"
}

// Formatação básica
// %v: Imprime o valor da variável (serve para todos os tipos).
// %d: Números decimais inteiros.
// %f: Números de ponto flutuante (floats). É possível delimitar casas decimais.
// %s: Strings.
// %T: Imprime o tipo da variável.
// %t: Valores booleanos.
// %p: Ponteiros (endereço de memória).
// %#v: Imprime a representação sintática de Go do valor (útil para structs).
//
// Para mais informações: https://pkg.go.dev/fmt

func main() {
	now := time.Now()
	nome := "Alice"
	idade := 30
	preco := 45.9912
	ativo := true

	pessoa := Pessoa{Nome: "John Doe", Idade: 25}

	// Uso do verbo universal %v
	fmt.Printf("1. Nome: %v, Idade: %v\n", nome, idade)

	// Verbos específicos e o Verbo de Tipo (%T)
	fmt.Printf("2. Nome é uma %T\n", nome)
	fmt.Printf("2. Ativo é uma %T\n", ativo)
	fmt.Printf("3. Idade (int): %d anos\n", idade)
	fmt.Printf("4. Ativo (bool): %t\n", ativo)

	// Formatação de float com 2 casas decimais (%.2f)
	fmt.Printf("5. Preço (float) sem limitação de casas decimais: R$ %f\n", preco)
	fmt.Printf("6. Preço (float) com limitação de casas decimais: R$ %.2f\n", preco)

	// Formatação de string
	fmt.Printf("7. Data atual: %s\n", now)
	fmt.Printf("8. Data atual (formatada): %s\n", now.Format("2006-01-02 15:04:05"))
	// Chama o método String() customizado, se não existir, chama o método String padrão da linguagem()
	fmt.Printf("9. Pessoa: %s\n", pessoa)
	fmt.Printf("10. Ponteiro de memória: %p, %p\n", &pessoa, &idade)

	// Uso do Verbo de representação de Go (%#v) para structs ou tipos mais complexos
	p := struct{ Nome string }{Nome: "Bob"}
	fmt.Printf("11. Representação de struct: %v\n", p)
	fmt.Printf("12. Representação de struct (sintática): %#v\n", p)

	// Uso do Sprintf
	fmt.Println(fmt.Sprintf("Minha primeira string formadata: `%s`", "Valdir"))
	stringFormatada := fmt.Sprintf("Minha primeira string formadata: `%s`", "Valdir")
	fmt.Println(stringFormatada)
}
