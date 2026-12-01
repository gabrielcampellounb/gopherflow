# Concorrência e seus limites

O executável chama `EvaluateConcurrent(program, GOMAXPROCS(0))`. A função otimiza a AST e pode distribuir **elementos de listas** ou **valores de campos de registros** entre workers. `GOMAXPROCS=1` desativa essa distribuição e mantém a avaliação sequencial. Com a opção de trace, a CLI usa a variante `EvaluateConcurrentWithTrace` com a mesma avaliação.

## Ver o agendamento

A opção `--trace-workers` mostra em `stderr` o tamanho do lote, o número de workers e os blocos entregues ao pool. Ela não altera o resultado do programa nem insere pausas artificiais. O [exemplo de aproximação de π](https://github.com/gabrielcampellounb/gopherflow/blob/main/examples/pi_workers.gf) foi preparado para demonstrar o mecanismo:

```sh
GOMAXPROCS=1 go run ./cmd/gopherflow --trace-workers examples/pi_workers.gf
GOMAXPROCS=4 go run ./cmd/gopherflow --trace-workers examples/pi_workers.gf
```

Com quatro workers, as 64 parcelas independentes são divididas em quatro blocos de 16. O `reduce` que soma as parcelas é executado sequencialmente depois que a lista está pronta. Veja o [roteiro completo para gravação](https://github.com/gabrielcampellounb/gopherflow/tree/main/examples).

## Quando existe um lote

O agendador só considera listas ou registros com pelo menos 32 itens e trabalho não literal suficiente. A regra atual exige pelo menos 16 itens não literais por worker e ao menos dois workers. Cada expressão candidata precisa ser **pura e fechada**: pode usar apenas vínculos introduzidos dentro do próprio item; chamadas, pipes e leituras de vínculos externos impedem o lote. A decisão é tomada sobre a AST já otimizada; muitas expressões constantes podem virar literais e deixar de justificar workers.

Os jobs percorrem trechos consecutivos em ordem. Os resultados são recolhidos na posição original, e erros são considerados na ordem dos trechos. Um job não agenda novos jobs. Não há promessa de ganho de desempenho para um programa específico; depende do formato da AST e da carga de trabalho.

## O que permanece sequencial

Chamadas, callbacks de `map`/`filter`/`reduce` e operações de CSV seguem a ordem da biblioteca padrão. Streams são materializados em memória; **não** há estágios de dataflow conectados por canais nem execução distribuída. Um callback pode conter uma lista elegível, e essa avaliação interna pode usar o pool da execução em andamento, mas as chamadas do callback continuam ordenadas.

Um teste com AST compartilhada verifica avaliações independentes, porém isso não autoriza múltiplas goroutines a modificarem o mesmo `Environment`: o ambiente usa mapas mutáveis sem sincronização geral. Consulte o [guia de testes](../TESTING.md) e o [código do agendador](https://github.com/gabrielcampellounb/gopherflow/blob/main/internal/evaluator/concurrent.go).
