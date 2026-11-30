# Condicionais e operadores lógicos

`if` é uma **expressão**: produz o valor do ramo escolhido. A condição deve ser `Bool`.

```gopherflow
let nota = 8 in
    if nota >= 7 then "aprovado" else "revisar";
```

Saída: `"aprovado"`. Apenas o ramo escolhido é avaliado. Assim, `if true then 3 else 1 / 0` produz `3`.

## Lógica booleana

`not` inverte um `Bool`. `and` e `or` operam sobre `Bool` e usam curto-circuito:

```gopherflow
false and (1 / 0 > 0);
```

Saída: `false`; a expressão da direita não é avaliada. Do mesmo modo, `true or (1 / 0 > 0)` retorna `true`. Se o lado necessário não for `Bool`, ocorre erro de tipo. Os operadores aceitam valores booleanos, não uma noção geral de “verdadeiro” para números ou strings.

## Comparação

`<`, `<=`, `>` e `>=` comparam `Number`. `==` e `!=` também se aplicam a outros valores, conforme as [regras de igualdade](tipos.md#igualdade). O operador `%` usa resto numérico; divisão e resto por zero produzem erro. Consulte a [tabela de precedência](sintaxe.md#precedencia) ao combinar operadores.
