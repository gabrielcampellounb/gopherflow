# Funções, closures e recursão

Uma função nomeada é definida antes da expressão principal:

```gopherflow
def quadrado(x) = x * x;
quadrado(5);
```

Saída: `25`. A função anônima `fn(x) => expressão` também é um valor e pode ser atribuída por `let` ou passada a `map`, `filter` e outras operações.

## Escopo léxico e closures

Uma closure conserva o ambiente em que foi criada:

```gopherflow
let fator = 3 in
    let multiplicar = fn(x) => x * fator in
        multiplicar(4);
```

Saída: `12`. `fator` é encontrado no ambiente capturado, enquanto `x` pertence à chamada. Cada chamada cria um ambiente filho com os parâmetros.

As definições de topo ficam em um ambiente compartilhado, permitindo recursão e referências entre definições. O argumento e a função chamada são avaliados antes de entrar no corpo, na ordem da expressão.

## Recursão

```gopherflow
def fatorial(n) = if n <= 1 then 1 else n * fatorial(n - 1);
fatorial(5);
```

Saída: `120`. O interpretador aceita até 1.024 chamadas de função ativas, incluindo chamadas feitas por callbacks de dataflow. Exceder o limite gera erro de execução. Não há otimização geral de chamadas de cauda documentada.

## Aridade

A quantidade de argumentos precisa corresponder à quantidade de parâmetros. Em `map`, `filter`, `flatMap`, `keyBy` e `forEach`, o callback recebe um item; em `reduce`, recebe acumulador e item. A biblioteca valida essa aridade mesmo quando a entrada está vazia. Veja a [referência](../dados/biblioteca.md).
