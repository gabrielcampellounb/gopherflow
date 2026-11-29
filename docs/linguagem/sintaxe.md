# Sintaxe, operadores e precedência

Um programa contém zero ou mais definições `def`, cada uma terminada por `;`, seguidas por **uma expressão principal**. Esta pode terminar com `;`. Não há sequência arbitrária de comandos no topo.

```gopherflow
def quadrado(x) = x * x;
quadrado(3 + 1);
```

Saída: `16`.

## Léxico

- Identificadores: `[A-Za-z][A-Za-z0-9_]*`; são distintos de palavras reservadas.
- Números escritos no programa: dígitos com parte decimal opcional, como `10` e `10.25`. O sinal `-` é operador prefixo. Células numéricas de CSV aceitam uma forma decimal mais ampla.
- Strings: aspas duplas; escapes `\"`, `\\`, `\n`, `\r` e `\t`.
- Literais: `true`, `false` e `null`.
- Os espaços em branco separam tokens. A sintaxe atual não define comentários.

O lexer registra linha e coluna, contando caracteres Unicode para a coluna e bytes para o offset. As regras formais estão na [especificação](https://github.com/gabrielcampellounb/gopherflow/blob/main/LANGUAGE.md).

## Precedência

Da maior para a menor:

| Nível | Formas ou operadores |
| --- | --- |
| 1 | Chamada `()`, campo `.`, índice `[]` |
| 2 | Prefixos `-` e `not` |
| 3 | `*`, `/`, `%` |
| 4 | `+`, `-` |
| 5 | `<`, `<=`, `>`, `>=` |
| 6 | `==`, `!=` |
| 7 | `and` |
| 8 | `or` |
| 9 | `|>` |

Operadores binários do mesmo nível associam à esquerda: `10 - 3 - 2` vale `5`. Comparações relacionais não podem ser encadeadas diretamente: `1 < 2 < 3` é erro sintático; use parênteses se a comparação composta fizer sentido. Chamadas e acessos ligam antes do prefixo: `-xs[0]` nega o elemento acessado.

`|>` também associa à esquerda. `x |> f |> g` equivale a `g(f(x))`; `x |> f(a)` equivale a `f(x, a)`. `let`, `if` e `fn` entram diretamente em posições de expressão de precedência zero. Para usá-los como operando binário, coloque parênteses, como `1 + (if true then 2 else 3)`.

## Erros e limites estruturais

O parser rejeita definições, parâmetros e campos repetidos, vírgulas finais e entrada extra após a expressão principal. Ele limita o aninhamento sintático a 4.096 níveis e a profundidade de cada caminho da AST de expressão a 1.024 nós. Esses limites não restringem da mesma maneira listas largas e rasas.
