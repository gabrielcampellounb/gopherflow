# Arquitetura do interpretador

O executável em `cmd/gopherflow` lê um arquivo `.gf` (ou a expressão `null` sem argumento), analisa a fonte, avalia a AST e escreve o valor final. A CLI usa `EvaluateConcurrent`, que otimiza a árvore antes da avaliação, ou `EvaluateConcurrentWithTrace` quando `--trace-workers` é solicitado. Os pontos de entrada `Evaluate` e `EvaluateIn` do pacote interno oferecem avaliação sequencial.

```mermaid
flowchart LR
    A[Arquivo .gf] --> B[Lexer]
    B --> C[Tokens]
    C --> D[Parser]
    D --> E[AST]
    E --> F[Optimize]
    F --> G[Evaluator]
    G --> H[Runtime]
    G --> I[Stdlib]
    I --> H
    G --> J[Valor impresso]
```

| Pacote | Responsabilidade |
| --- | --- |
| [`internal/token`](https://github.com/gabrielcampellounb/gopherflow/tree/main/internal/token) | Tipos de token, palavras reservadas e posições. |
| [`internal/lexer`](https://github.com/gabrielcampellounb/gopherflow/tree/main/internal/lexer) | Reconhece tokens sob demanda e sinaliza erros léxicos. |
| [`internal/parser`](https://github.com/gabrielcampellounb/gopherflow/tree/main/internal/parser) | Analisa a gramática, precedência e limites estruturais. |
| [`internal/ast`](https://github.com/gabrielcampellounb/gopherflow/tree/main/internal/ast) | Modela expressões e definições, com posição e representação textual. |
| [`internal/evaluator`](https://github.com/gabrielcampellounb/gopherflow/tree/main/internal/evaluator) | Percorre a AST, resolve nomes, chama funções, otimiza e agenda lotes. |
| [`internal/runtime`](https://github.com/gabrielcampellounb/gopherflow/tree/main/internal/runtime) | Valores, ambientes léxicos, igualdade e formatação da saída. |
| [`internal/stdlib`](https://github.com/gabrielcampellounb/gopherflow/tree/main/internal/stdlib) | Funções nativas de dataflow e entrada/saída de CSV. |

## Do texto ao valor

1. `lexer.New` cria o scanner, e `parser.Parse` solicita tokens conforme avança.
2. O parser descendente recursivo constrói nós da AST. Para operadores binários, usa escalada de precedência; os sufixos de chamada, campo e índice são analisados antes dos operadores infixos.
3. `Optimize` produz uma AST equivalente para os casos seguros implementados, sem mutar a AST de entrada.
4. O avaliador interpreta os nós. Ambientes encadeados dão escopo léxico a `let`, parâmetros e closures. A biblioteca padrão é registrada no ambiente inicial.
5. `runtime.WriteValue` escreve o resultado em `stdout`; erros vão para `stderr`. Sucesso usa código 0; erro de leitura, análise, execução ou escrita usa 1; uso inválido da CLI usa 2.

O pacote `stdlib` recebe um invocador de funções por meio de `runtime.FunctionInvoker`. Assim, callbacks escritos em GopherFlow são executados pelo avaliador sem criar uma dependência circular entre os pacotes.

Veja [otimização](otimizacao.md), [concorrência](concorrencia.md) e o [guia de estudo em PDF](../GopherFlow-guia-de-estudo.pdf). O PDF registra uma revisão anterior; para detalhes sujeitos a mudança, consulte também os arquivos Go atuais.
