# Tutorial para iniciantes

Cada exemplo abaixo é um **programa completo**: salve um bloco como `.gf` e execute conforme [primeiros passos](comecando.md). O programa pode conter definições `def` antes de uma expressão principal. O último `;` da expressão principal é opcional.

## Valores e vínculos

`let` associa um nome a um valor apenas dentro do corpo após `in`:

```gopherflow
let preco = 12.5 in preco * 2;
```

Saída: `25`. Vínculos são imutáveis: não existe comando de atribuição destrutiva. O tipo é verificado durante a execução; por exemplo, `1 + "texto"` gera erro.

## Decidir com uma expressão

```gopherflow
let temperatura = 31 in
    if temperatura > 30 then "quente" else "amena";
```

Saída: `"quente"`. A condição precisa produzir `Bool`, e apenas o ramo escolhido é avaliado. Veja [condicionais e lógica](linguagem/condicionais.md).

## Criar e chamar funções

```gopherflow
def dobro(n) = n * 2;
dobro(7);
```

Saída: `14`. Uma função anônima usa `fn(x) => expressão`. Ela pode ser passada como argumento:

```gopherflow
[1, 2, 3] |> map(fn(n) => n * 2);
```

A operação `map` retorna um `Stream`, cuja impressão na CLI é `<stream len=3>`. Para ver um número calculado, encadeie uma redução:

```gopherflow
[1, 2, 3]
|> map(fn(n) => n * 2)
|> reduce(0, fn(total, n) => total + n);
```

Saída: `12`. O [guia de funções](linguagem/funcoes.md) mostra closures e recursão.

## Listas, registros e composição

```gopherflow
let pessoa = {nome: "Ana", pontos: [4, 8]} in
    pessoa.nome;
```

Saída: `"Ana"`. A lista pode ser indexada por posição a partir de zero: `pessoa.pontos[1]` resulta em `8`. Um registro também aceita chave calculada do tipo `String`, como `pessoa["nome"]`. Consulte [tipos e coleções](linguagem/tipos.md).

Continue com o [exemplo completo de CSV](dados/pipelines.md) ou use a [referência da biblioteca](dados/biblioteca.md).
