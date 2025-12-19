package domain

type PessoaRepository interface {
	Create(p Pessoa) error
}
