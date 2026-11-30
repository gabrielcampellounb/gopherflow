# Validação do comportamento implementado

Use Go 1.27 e as ferramentas locais instaladas por `make tools`.

```sh
make build
make check
make coverage
```

`make check` verifica formatação, vet, staticcheck, testes e detector de corridas.
Os testes de processo verificam a saída padrão, a saída de erros e os
códigos de saída do programa de linha de comando. Os testes do CLI executam
arquivos reais e verificam erros de leitura, análise e avaliação. A cobertura
mede quais partes do código foram executadas pela suíte.

A suíte cobre tokens e posições, escapes existentes, limites numéricos,
precedência e associatividade, estrutura e reconstrução da AST, aritmética,
igualdade, erros e ordem de avaliação, isolamento de vínculos e representação
determinística dos valores. Avaliações independentes compartilham uma AST em um
teste paralelo; isso não implica que um Environment mutável possa ser escrito
simultaneamente por várias goroutines.

Os testes de conformidade exercitam registros, acesso a campos, chamadas e
pipelines com e sem otimização, incluindo a ordem dos efeitos. Os testes de
dataflow cobrem as operações da biblioteca padrão e um pipeline CSV completo.
O fuzzing do avaliador usa um ambiente isolado sem vínculos de acesso a arquivos.

## Avaliação concorrente da AST

O CLI usa `EvaluateConcurrent`, que otimiza a AST antes de agendar lotes.
O limite de workers vem de `GOMAXPROCS`. Com `GOMAXPROCS=1`, a avaliação
ocorre em sequência. Os pontos de entrada `Evaluate` e `EvaluateIn` também
oferecem avaliação sequencial.

Listas e registros com trabalho suficiente podem distribuir seus elementos ou
campos entre workers, desde que todos sejam expressões puras que só dependam
de vínculos internos ao próprio item. Chamadas, callbacks de dataflow e
acessos a vínculos externos seguem a ordem sequencial. Dentro de um callback,
lotes puros podem usar o pool da avaliação em andamento. Os resultados dos
workers são recolhidos pela posição original, inclusive quando mais de um
item falha. Os testes verificam a execução simultânea, o limite do pool,
a ordem dos resultados e erros e a ordem dos efeitos.

## Testes de fuzzing

As sementes e os casos de regressão em `testdata/fuzz` rodam com `go test ./...`.
Para explorar novos casos, execute cada alvo separadamente:

```sh
go test ./internal/lexer -run='^$' -fuzz='^FuzzLexerProgress$' -fuzztime=30s
go test ./internal/parser -run='^$' -fuzz='^FuzzParser$' -fuzztime=30s
go test ./internal/evaluator -run='^$' -fuzz='^FuzzArithmetic$' -fuzztime=30s
go test ./internal/evaluator -run='^$' -fuzz='^FuzzEvaluation$' -fuzztime=30s
```

As propriedades verificam progresso e EOF estável, reconstrução da AST,
aritmética contra operações nativas de Go e avaliação determinística sem pânico.
Entradas recursivas são limitadas em tamanho para manter as campanhas práticas.
Testes de fuzzing por tempo limitado não esgotam todas as entradas possíveis.

## Desempenho

```sh
go test ./internal/lexer ./internal/evaluator -run='^$' -bench=. -benchmem
```

Os testes de desempenho medem a tokenização e a avaliação de uma AST já
analisada. Compare revisões na mesma máquina, com múltiplas amostras; não use
limites de tempo fixos como testes de correção.
