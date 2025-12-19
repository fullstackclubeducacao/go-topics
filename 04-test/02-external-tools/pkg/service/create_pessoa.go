package service

import (
	"external_tools/04-test/02-external-tools/pkg/domain"
)

func NewCreatePessoa(pessoaRepository domain.PessoaRepository) *CreatePessoa {
	return &CreatePessoa{
		pessoaRepository: pessoaRepository,
	}
}

type CreatePessoa struct {
	pessoaRepository domain.PessoaRepository
}

type CreatePessoaInput struct {
	Nome  string
	Idade int
}

func (s *CreatePessoa) Execute(input CreatePessoaInput) error {
	newPerson, err := domain.NewPessoa(input.Nome, input.Idade)
	if err != nil {
		return err
	}
	return s.pessoaRepository.Create(newPerson)
}
