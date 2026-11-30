# Biblioteca padrão de dados

As operações abaixo são funções disponíveis no ambiente inicial do interpretador, e **não** palavras reservadas. Todas recebem argumentos posicionais. `List` e `Stream` são aceitos pelas operações de transformação; `source` lê CSV e `sink` grava CSV. O uso de `|>` passa o resultado anterior como primeiro argumento.

| Operação | Forma | Resultado e regra principal |
| --- | --- | --- |
| `source` | `source(path)` | Lê CSV local e retorna `Stream` de registros. `path` deve ser `String`. |
| `filter` | `filter(data, f)` | Mantém itens cujo `f(item)` retorna `Bool(true)`; retorna `Stream`. |
| `map` | `map(data, f)` | Aplica `f(item)` a cada item; retorna `Stream`. |
| `flatMap` | `flatMap(data, f)` | Concatena, em ordem, as listas ou streams devolvidos por `f(item)`. |
| `take` | `take(data, n)` | Retorna `Stream` com até `n` primeiros itens; `n` é inteiro não negativo. |
| `keyBy` | `keyBy(data, f)` | Retorna `Record` cujas chaves `String` apontam para streams de itens. |
| `reduce` | `reduce(data, inicial, f)` | Aplica `f(acumulador, item)` em ordem; retorna o acumulador final. |
| `forEach` | `forEach(data, f)` | Chama `f(item)` em ordem e retorna `null`. |
| `sink` | `sink(data, path)` | Grava registros em CSV local e retorna `null`. |

## Seleção e transformação

```gopherflow
[1, 2, 3, 4]
|> filter(fn(x) => x % 2 == 0)
|> map(fn(x) => x * 10)
|> reduce(0, fn(soma, x) => soma + x);
```

Saída: `60`. `filter` exige retorno `Bool`; `map` aceita qualquer valor devolvido pelo callback. `take([1, 2, 3], 2)` devolve um `Stream` com dois itens, apresentado como `<stream len=2>` pela CLI.

## Expansão e agrupamento

```gopherflow
[2, 3]
|> flatMap(fn(x) => [x, x * 10])
|> take(3)
|> reduce(0, fn(soma, x) => soma + x);
```

Saída: `25`. O resultado lógico de `flatMap` é `[2, 20, 3, 30]`; `take(3)` mantém o prefixo. Um callback de `flatMap` que devolva um escalar gera erro.

```gopherflow
let grupos = keyBy(
    [{uf: "DF", valor: 2}, {uf: "BA", valor: 5}, {uf: "DF", valor: 3}],
    fn(item) => item.uf
) in
    grupos["DF"] |> reduce(0, fn(total, item) => total + item.valor);
```

Saída: `5`. `keyBy` exige chave `String`; colchetes permitem acessar chaves que não seriam identificadores válidos, como `grupos["Rio de Janeiro"]`.

## Efeitos e erros

`forEach` ignora o resultado de cada callback e pode ser usado com operações com efeitos, como `sink`. Os callbacks são chamados em ordem. A aridade é verificada antes de percorrer os itens, inclusive em entradas vazias: um callback de `reduce` recebe **dois** argumentos; os demais callbacks recebem **um**. Erros em callbacks interrompem a operação e indicam o número do item, começando em 1.

Para regras de cabeçalho, tipos de célula e substituição do destino, consulte [pipelines e CSV](pipelines.md). A [especificação completa](https://github.com/gabrielcampellounb/gopherflow/blob/main/LANGUAGE.md) continua como referência normativa.
