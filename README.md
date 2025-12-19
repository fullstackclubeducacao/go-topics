# Go Topics

Repositório de estudos e exemplos práticos sobre tópicos fundamentais da linguagem Go.

## Estrutura do Projeto

```
go-topics/
├── 01-fmt/              # Pacote fmt - Entrada e Saída
├── 02-context/          # Context API
├── 03-concurrency/      # Concorrência em Go
└── 04-test/             # Testes automatizados
```

## Conteúdo

### 01 - Pacote fmt

Exemplos de formatação de entrada e saída.

- `01-out/` - Funções de output (`Print`, `Println`, `Printf`)
- `02-in/` - Funções de input (`Scan`, `Scanf`)

### 02 - Context

Uso do pacote `context` para controle de cancelamento e propagação de valores.

- `01-with-cancel/` - Cancelamento manual com `context.WithCancel`
- `02-with-timeout/` - Timeout automático com `context.WithTimeout`
- `03-with-deadline/` - Deadline com `context.WithDeadline`
- `04-with-value/` - Propagação de valores com `context.WithValue`

### 03 - Concorrência

Exemplos de padrões de concorrência em Go.

| Diretório | Tópico |
|-----------|--------|
| `01-goroutines/` | Introdução a goroutines |
| `02-wait_group/` | Sincronização com `sync.WaitGroup` |
| `03-channels/` | Comunicação via channels |
| `04-select/` | Statement `select` para múltiplos channels |
| `05-for-select/` | Padrão for-select loop |
| `06-done_channel/` | Padrão done channel para sinalização |
| `07-buffered_unbuffered/` | Channels com e sem buffer |
| `08-pipeline/` | Padrão pipeline |
| `09-mutex/` | Sincronização com `sync.Mutex` |

### 04 - Testes

Testes automatizados em Go.

- `01-basics/` - Fundamentos de testes com o pacote `testing`
- `02-external-tools/` - Ferramentas externas (testify, gomock)

## Requisitos

- Go 1.25+

## Executando os Exemplos

```bash
# Executar um exemplo específico
go run 01-fmt/01-out/01-print.go

# Executar testes
go test ./04-test/... -v
```

## Dependências (para testes)

```bash
# Testify - assertions e mocks
go get github.com/stretchr/testify

# GoMock - geração de mocks
go get go.uber.org/mock/mockgen
```

## Referências

- [Documentação Oficial do Go](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
