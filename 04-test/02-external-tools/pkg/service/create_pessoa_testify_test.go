package service_test

import (
	"errors"
	"testing"

	"external_tools/04-test/02-external-tools/pkg/domain"
	"external_tools/04-test/02-external-tools/pkg/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockPessoaRepository é a implementação, o mock do PessoaRepository
type MockPessoaRepository struct { //Somente para testes
	mock.Mock
}

func (m *MockPessoaRepository) Create(p domain.Pessoa) error {
	args := m.Called(p)
	return args.Error(0)
}

func TestCreatePessoa_Execute_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockPessoaRepository)
	createPessoa := service.NewCreatePessoa(mockRepo)

	input := service.CreatePessoaInput{
		Nome:  "João",
		Idade: 25,
	}

	expectedPessoa := domain.Pessoa{
		Nome:  "João",
		Idade: 25,
	}

	// Registrando a chamada esperada do mock
	mockRepo.On("Create", expectedPessoa).Return(nil)

	// Act
	err := createPessoa.Execute(input)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestCreatePessoa_Execute_RepositoryError(t *testing.T) {
	// Arrange
	mockRepo := new(MockPessoaRepository)
	createPessoa := service.NewCreatePessoa(mockRepo)

	input := service.CreatePessoaInput{
		Nome:  "Maria",
		Idade: 30,
	}

	expectedPessoa := domain.Pessoa{
		Nome:  "Maria",
		Idade: 30,
	}

	expectedError := errors.New("erro ao salvar no banco de dados")
	mockRepo.On("Create", expectedPessoa).Return(expectedError)

	// Act
	err := createPessoa.Execute(input)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockRepo.AssertExpectations(t)
}
