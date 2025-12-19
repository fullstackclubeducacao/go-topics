package externaltools

import "errors"

type Calculator struct{}

func NewCalculator() *Calculator {
	return &Calculator{}
}

func (c *Calculator) Sum(num1 int, num2 int) int {
	return num1 + num2
}

func (c *Calculator) Divide(num1 int, num2 int) (error, int) {
	if num2 == 0 {
		return errors.New("divisão por zero não permitida"), 0
	}

	return nil, num1 / num2
}

func (c *Calculator) Subtract(num1 int, num2 int) int {
	return num1 - num2
}
