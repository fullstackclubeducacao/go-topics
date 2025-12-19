# Testes automatizados em GO

## Regas de Nomenclatura

- Arquivos de teste deve terminar com o sufixo **\_test.go**
- Funções ou métodos de testes devem seguir a seguinte estrutura:

```go
func TestXxx(t *testing.T) {
// seu código
}
```

Exemplo de função:

```go
func TestNomeDaMinhaFuncaoDeTeste(t *testing.T) {
// seu código
}
```

## Ferramentas para escrita de testes

\*testing.T: O objeto principal, parâmetro de toda função de testes, fornece métodos para:

- Reportar falhas: **t.Fail()**, **t.Error()**, **t.Fatal()**
- Logar informações: **t.Log()**
- Pular testes: **t.Skip()**
- Gerenciar subtestes **t.Run()**

Diferença entre **t.Fatal()** vs. **t.Error()**:

- **t.Error()**: Marca o teste como falho, mas continua a execução do teste atual.
- **t.Fatal()**: Marca o teste como falho e interrompe imediatamente a execução do teste atual. Recomendado para falhas que tornam o restante do teste inútil.

## Recomendações

O nome do pacote dos arquivos de testes deve seguir ter o prefixo **\_test**

Exemplo:

- Nome do pacote principal: basics
- Nome do pacote de testes: basics_test

## Executando os testes

**IMPORTANTE**: Para executar os testes,é necessário que o projeto tenha um módulo inicializado. (go mod init)

Para executar todos os testes do seu projeto a partir do diretório raiz.

```bash
go test ./...
```

Para executar os testes com saída verbosa, acrescente o parâmetro **-v**:

```bash
go test ./... -v
```

## Cobertura de testes

Para gerar a cobertura de testes do seu código, acrescente o parâmetro **-coverprofile={nome do arquivo de saída}**

```bash
go test ./... -v -coverprofile=arquivo_cobertura_dos_meus_testes.out
```

Para visualizar a cobertura em HTML, utilize o seguinte comando:

```bash
go tool cover -html=arquivo_cobertura_dos_meus_testes.out
```

## Referências

- [https://pkg.go.dev/testing#pkg-index](https://pkg.go.dev/testing#pkg-index)
- [https://pkg.go.dev/cmd/go#hdr-Testing_flags](https://pkg.go.dev/cmd/go#hdr-Testing_flags)
