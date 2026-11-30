# Testes e validação

Execute os comandos a partir da raiz do repositório, com Go 1.27 ou versão compatível:

```sh
go test ./...
go vet ./...
```

`go test ./...` percorre os pacotes da CLI, tokens, lexer, parser, AST, avaliador, runtime e biblioteca padrão. `go vet ./...` faz análise estática básica. Os testes existentes verificam casos válidos e inválidos, posição de erros, precedência, valores, funções, otimização, concorrência, CSV e comportamento do processo da CLI.

## Verificações adicionais

```sh
go test -race ./...
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

O detector de corridas depende de uma plataforma e toolchain compatíveis; a cobertura mede código exercitado pelos testes, não prova ausência de falhas. Esses comandos são opções de validação e devem ser relatados como executados somente quando forem efetivamente rodados.

O `Makefile` contém atalhos como `make test`, `make coverage` e `make check`. `make check` também invoca `staticcheck` e o detector de corridas; em Windows, use os comandos Go diretamente ou instale ferramentas Unix compatíveis para executar o `Makefile`.

O projeto inclui sementes de fuzzing e alvos separados para lexer, parser e avaliador. As sementes rodam durante `go test`; campanhas prolongadas precisam ser iniciadas explicitamente. Consulte o [guia técnico de testes](../TESTING.md) para os comandos exatos, escopo e limites de cada verificação.

## Verificar exemplos da documentação

Programas GopherFlow aparecem em blocos `gopherflow` nas páginas. Salve um bloco completo como `.gf`, execute `go run ./cmd/gopherflow arquivo.gf` e compare a saída indicada. Para exemplos de CSV, crie os arquivos de entrada no diretório de trabalho e confira o arquivo de saída. A apresentação da CLI de um `Stream` é um resumo como `<stream len=3>`; para inspecionar valores, use `reduce`, `sink` ou acesso a um grupo de `keyBy`.
