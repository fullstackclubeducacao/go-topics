package basics_test

import (
	"testing"
	basics "tests_basics"
)

func TestMeuPrimeiroTestAutomatizado(t *testing.T) {
	t.Skip()
	t.Log("Minha primeira linha de código utilizando testes")
	t.Log("Novo log")
	// t.Fail()
}

func TestCalculator_Sum(t *testing.T) {
	// TDD - Test Driven Development
	//
	// AAA - arrange, act, assert

	// Arrange
	calculator_instance := basics.NewCalculator()

	// Act
	result := calculator_instance.Sum(2, 2)

	// Assert
	if result == 4 { // expected result
		t.Log("Minha calculadora está funcionando")
	} else {
		t.Fatalf("O método de somar está calculando errado. Valor esperado: %d, valor calculado: %d", 4, result)
	}
	t.Log("Mensagem final do teste")
}

func TestCalculator_Division(t *testing.T) {
	// Arrange
	calculator_instance := basics.NewCalculator()

	t.Run("Divisão de números inteiros maiores que zero", func(t *testing.T) {
		_, result := calculator_instance.Divide(2, 2)

		if result != 1 {
			t.Fatalf(
				"Divisão calculada errado. %d / %d, resultado esperado %d, calculado %d.",
				2,
				2,
				1,
				result,
			)
		}
	})

	t.Run("Divisão por zero", func(t *testing.T) {
		err, _ := calculator_instance.Divide(2, 0)

		if err == nil {
			t.Fatal("Não deveria permitir uma divisão por 0.")
		}
	})
}

// Table Driven Tests

func TestCalculator_Subtract(t *testing.T) {
	scenarios := []struct {
		Name     string
		Num1     int
		Num2     int
		Expected int
	}{
		{
			Name:     "Subtração de número inteiros positivos",
			Num1:     10,
			Num2:     3,
			Expected: 7,
		},
		{
			Name:     "Subtração de número inteiros negativos",
			Num1:     -2,
			Num2:     -2,
			Expected: 0,
		},
		{
			Name:     "Subtração de número inteiros positivo por negativo",
			Num1:     10,
			Num2:     -2,
			Expected: 12,
		},
	}

	calculator_instance := basics.NewCalculator()

	for _, tt := range scenarios {
		t.Run(tt.Name, func(t *testing.T) {
			result := calculator_instance.Subtract(tt.Num1, tt.Num2)
			if result != tt.Expected {
				t.Errorf("Subtração calculada errado. %d - %d, resultado esperado %d, calculado %d.",
					tt.Num1,
					tt.Num2,
					tt.Expected,
					result,
				)
			}
		})
	}
}
