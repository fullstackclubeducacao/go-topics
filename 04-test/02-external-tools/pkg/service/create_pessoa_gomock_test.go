package service_test

import (
	"errors"
	"testing"

	"external_tools/04-test/02-external-tools/pkg/domain"
	"external_tools/04-test/02-external-tools/pkg/mocks"
	"external_tools/04-test/02-external-tools/pkg/service"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestCreatePessoa_ExecuteGoMock_Success(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockPessoaRepository(ctrl)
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
	mockRepo.EXPECT().Create(expectedPessoa).Return(nil)

	// Act
	err := createPessoa.Execute(input)

	// Assert
	assert.NoError(t, err)
}

func TestCreatePessoa_ExecuteGoMock_RepositoryError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockPessoaRepository(ctrl)
	createPessoa := service.NewCreatePessoa(mockRepo)

	input := service.CreatePessoaInput{
		Nome:  "Maria",
		Idade: 30,
	}

	// expectedPessoa := domain.Pessoa{
	// 	Nome:  "Maria",
	// 	Idade: 30,
	// }

	expectedError := errors.New("erro ao salvar no banco de dados")
	mockRepo.EXPECT().Create(gomock.Any()).Return(expectedError)

	// Act
	err := createPessoa.Execute(input)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
}
