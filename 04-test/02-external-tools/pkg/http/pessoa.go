package http

import (
	"encoding/json"
	"net/http"

	"external_tools/04-test/02-external-tools/pkg/service"
)

type PessoaHandler struct {
	createPessoa *service.CreatePessoa
}

func NewPessoaHandler(createPessoa *service.CreatePessoa) *PessoaHandler {
	return &PessoaHandler{
		createPessoa: createPessoa,
	}
}

type CreatePessoaRequest struct {
	Nome  string `json:"nome"`
	Idade int    `json:"idade"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *PessoaHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req CreatePessoaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
		return
	}

	input := service.CreatePessoaInput{
		Nome:  req.Nome,
		Idade: req.Idade,
	}

	if err := h.createPessoa.Execute(input); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
}
