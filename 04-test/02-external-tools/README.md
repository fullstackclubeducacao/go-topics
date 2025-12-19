# Utilizando a biblioteca Testify

Repositório GitHub [https://github.com/stretchr/testify/tree/master](https://github.com/stretchr/testify/tree/master)

Diferença entre pacotes **assert** e **require**:

- **assert**: Métodos deste pacote, marcam o teste como falho, mas continua a execução até o final.
- **require**: Métodos deste pacote, marcam o teste como falho e interrompe imediatamente a execução do teste atual. Recomendado para falhas que tornam o restante do teste inútil.

## Mocks

## Gomock

**-package**: O nome do pacote que será gerado nos arquivos
**-typed**: Todos os métodos gerados terão tipo seguro ou definido. Exatamente igual à interface.
**-source**: Caminho do arquivo onde contém 1 ou mais interfaces para gerar os mocks.
**-destination**: Caminho de destino do arquivo de mock gerado

```bash
mockgen -package=mocks -typed -source=./pkg/domain/pessoa_repository.go -destination=pkg/mocks/pessoa_repository.go
```
