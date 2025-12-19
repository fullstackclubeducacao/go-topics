package externaltools_test

import (
	externaltools "external_tools/04-test/02-external-tools"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculator_Sum(t *testing.T) {
	// TDD - Test Driven Development
	//
	// AAA - arrange, act, assert

	// Arrange
	calculator_instance := externaltools.NewCalculator()

	// Act
	result := calculator_instance.Sum(2, 2)

	// Assert
	// assert.Equal(t, 5, result)
	// assert.Equal(t, 5, result, fmt.Sprintf("O método de somar está calculando errado. Valor esperado: %d, valor calculado: %d", 4, result))
	assert.Equalf(t, 4, result, "O método de somar está calculando errado. Valor esperado: %d, valor calculado: %d", 4, result)
	t.Log("Mensagem final do teste")
}
