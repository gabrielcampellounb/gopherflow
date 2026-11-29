# Otimização da AST

A CLI chama `EvaluateConcurrent`, que primeiro passa o programa por `Optimize`. A otimização reescreve a árvore até não haver mais mudanças. A AST original não é modificada: nós não alterados podem ser compartilhados, enquanto os caminhos alterados são copiados.

## Reescritas implementadas

- Dobra de operações unárias e binárias sobre literais quando a avaliação produz um literal válido.
- Simplificação de `if` com condição booleana literal, sem avaliar o ramo descartado.
- Curto-circuito de `false and ...` e `true or ...` com lado esquerdo literal.
- Redução de casos seguros de `let` com valor literal e corpo literal ou referência direta ao vínculo.
- Simplificação de índice de lista literal com elementos literais.
- Conversão de `x |> f` em `f(x)` e de `x |> f(a)` em `f(x, a)` para avaliação.

Por exemplo, `2 + 3 * 4` pode ser reduzido a `14`. Uma expressão com chamada de função não é executada antecipadamente apenas para dobrar uma constante: chamadas podem ter efeitos ou falhar. A dobra usa as regras do próprio avaliador para casos restritos e mantém a expressão quando a redução seria inválida.

## Equivalência observável

Uma otimização precisa preservar valor, erros e ordem dos efeitos. Em `if true then 3 else 1 / 0`, o ramo de erro nunca deve ser executado. Em `let x = 1 / 0 in 3`, o valor de `x` precisa ser avaliado e a divisão deve continuar falhando. Essa diferença explica por que a simplificação de `let` é conservadora.

Os testes em [`internal/evaluator/optimize_test.go`](https://github.com/gabrielcampellounb/gopherflow/blob/main/internal/evaluator/optimize_test.go) e os testes de regressão comparam comportamentos com e sem otimização. Veja também a [arquitetura](arquitetura.md).
