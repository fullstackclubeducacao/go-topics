package domain

import "errors"

var (
	ErrWrongAge = errors.New("a idade da pessoa não pode ser negativa")
)

type Pessoa struct {
	Nome  string
	Idade int
}

func NewPessoa(nome string, idade int) (Pessoa, error) {
	if idade < 0 {
		return Pessoa{}, ErrWrongAge
	}
	return Pessoa{
		Nome:  nome,
		Idade: idade,
	}, nil
}

func (p *Pessoa) IsAdult() bool {
	return p.Idade >= 18
}

func (p *Pessoa) Clone() interface{} { //Tipo genérico
	// return "exemplo de retorno com interface"
	return Pessoa{
		Nome:  p.Nome,
		Idade: p.Idade,
	}
}
