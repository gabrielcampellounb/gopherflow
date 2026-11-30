# Tipos, listas e registros

GopherFlow usa **tipagem dinâmica**: valores carregam seu tipo durante a execução. O avaliador informa erro quando uma operação recebe tipos incompatíveis.

| Tipo | Exemplo ou origem | Observação |
| --- | --- | --- |
| `Number` | `12.5` | Implementado sobre `float64` em Go. |
| `String` | `"texto"` | Aceita os escapes documentados na sintaxe. |
| `Bool` | `true`, `false` | Exigido por `if`, `and`, `or` e `filter`. |
| `Null` | `null` | Valor distinto de string vazia. |
| `List` | `[1, 2]` | Sequência indexada a partir de zero. |
| `Record` | `{nome: "Ana"}` | Campos com nomes únicos. |
| `Function` | `fn(x) => x` | Captura o ambiente léxico. |
| `Stream` | Retorno de `source` ou `map` | Coleção da biblioteca, materializada em memória. |

`Builtin` é a representação interna das funções nativas da biblioteca padrão. Não existe sintaxe de literal `Stream` ou de anotação de tipo.

## Listas

```gopherflow
let valores = [10, 20, 30] in valores[1];
```

Saída: `20`. O índice precisa ser um `Number` inteiro, não negativo e menor que o comprimento. `valores[3]` gera erro de intervalo. Listas podem conter tipos diferentes.

## Registros

```gopherflow
let aluno = {nome: "Ana", notas: [8, 9]} in
    aluno.notas[0];
```

Saída: `8`. Nomes de campo literais devem ser identificadores válidos. Para acessar chaves vindas de CSV ou de `keyBy` com espaços, use uma expressão `String`:

```gopherflow
let linha = {cidade: "Brasilia"} in linha["cidade"];
```

Campos são avaliados na ordem do texto. Campo inexistente causa erro de execução. A CLI apresenta campos em ordem determinística ao imprimir um registro; a ordem de avaliação e a ordem de impressão são conceitos diferentes.

## Igualdade

`==` e `!=` comparam os valores das coleções, inclusive elementos aninhados: listas respeitam ordem; registros comparam chaves e valores independentemente da ordem dos campos. Streams comparam elementos e, quando houver, a ordem das colunas. Funções usam identidade: duas closures criadas separadamente não são iguais apenas por terem o mesmo corpo.
