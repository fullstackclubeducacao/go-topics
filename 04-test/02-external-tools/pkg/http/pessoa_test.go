package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"external_tools/04-test/02-external-tools/pkg/domain"
	httpHandler "external_tools/04-test/02-external-tools/pkg/http"
	"external_tools/04-test/02-external-tools/pkg/mocks"
	"external_tools/04-test/02-external-tools/pkg/service"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestPessoaHandler_Create(t *testing.T) {
	t.Run("deve criar pessoa com sucesso", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := mocks.NewMockPessoaRepository(ctrl)
		mockRepo.EXPECT().
			Create(domain.Pessoa{Nome: "João", Idade: 30}).
			Return(nil)

		createPessoa := service.NewCreatePessoa(mockRepo)
		handler := httpHandler.NewPessoaHandler(createPessoa)

		body := httpHandler.CreatePessoaRequest{
			Nome:  "João",
			Idade: 30,
		}
		bodyBytes, _ := json.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/pessoas", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("deve retornar erro 405 para método não permitido", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := mocks.NewMockPessoaRepository(ctrl)
		createPessoa := service.NewCreatePessoa(mockRepo)
		handler := httpHandler.NewPessoaHandler(createPessoa)

		req := httptest.NewRequest(http.MethodGet, "/pessoas", nil)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	})

	t.Run("deve retornar erro 400 para body inválido", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := mocks.NewMockPessoaRepository(ctrl)
		createPessoa := service.NewCreatePessoa(mockRepo)
		handler := httpHandler.NewPessoaHandler(createPessoa)

		req := httptest.NewRequest(http.MethodPost, "/pessoas", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)

		var response httpHandler.ErrorResponse
		json.NewDecoder(rec.Body).Decode(&response)
		assert.Equal(t, "invalid request body", response.Error)
	})

	t.Run("deve retornar erro 422 quando idade for negativa", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := mocks.NewMockPessoaRepository(ctrl)
		createPessoa := service.NewCreatePessoa(mockRepo)
		handler := httpHandler.NewPessoaHandler(createPessoa)

		body := httpHandler.CreatePessoaRequest{
			Nome:  "Maria",
			Idade: -5,
		}
		bodyBytes, _ := json.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/pessoas", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

		var response httpHandler.ErrorResponse
		json.NewDecoder(rec.Body).Decode(&response)
		assert.Equal(t, domain.ErrWrongAge.Error(), response.Error)
	})

	t.Run("deve retornar erro 422 quando repositório falhar", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := mocks.NewMockPessoaRepository(ctrl)
		mockRepo.EXPECT().
			Create(gomock.Any()).
			Return(assert.AnError)

		createPessoa := service.NewCreatePessoa(mockRepo)
		handler := httpHandler.NewPessoaHandler(createPessoa)

		body := httpHandler.CreatePessoaRequest{
			Nome:  "Pedro",
			Idade: 25,
		}
		bodyBytes, _ := json.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/pessoas", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	})
}
