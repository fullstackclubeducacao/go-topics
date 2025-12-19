package domain_test

import (
	"external_tools/04-test/02-external-tools/pkg/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPessoa_NewPessoa(t *testing.T) {
	//Caminho Feliz
	p, err := domain.NewPessoa("Boa pessoa", 100)
	assert.Nil(t, err)
	expected := domain.Pessoa{
		Nome:  "Boa pessoa",
		Idade: 100,
	}
	assert.Equal(t, expected, p)
	// Caminho alternativo - com erro
	_, err = domain.NewPessoa("Não existe", -10)
	assert.NotNil(t, err)
	assert.Error(t, err)
	assert.EqualError(t, err, domain.ErrWrongAge.Error())
}

func TestPessoa_Clone(t *testing.T) {
	origin := domain.Pessoa{
		Nome:  "João",
		Idade: 29,
	}
	clone := origin.Clone()
	assert.IsType(t, domain.Pessoa{}, clone)
	assert.Equal(t, origin, clone)
}

func TestPessoa_IsAdult(t *testing.T) {
	//Caminho feliz - verdadeiro
	origin := domain.Pessoa{
		Nome:  "João",
		Idade: 29,
	}
	require.True(t, origin.IsAdult(), "deveria retornar true para adulto")
	// Caminho Alternativo - falso
	origin.Idade = 16
	assert.False(t, origin.IsAdult(), "deveria retornar false para adulto")
}
