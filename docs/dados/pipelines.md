# Pipelines e CSV

O operador `|>` compõe chamadas: `dados |> filter(f) |> map(g)` significa `map(filter(dados, f), g)`. Se o lado direito já é uma chamada, o valor à esquerda vira seu primeiro argumento: `dados |> take(2)` equivale a `take(dados, 2)`.

As operações aceitam `List` ou `Stream`, percorrem os itens na ordem de entrada e produzem os resultados descritos na [referência da biblioteca](biblioteca.md). Nesta implementação, cada estágio é executado em sequência e materializa seu resultado em memória.

## Exemplo completo: filtrar e converter temperaturas

Na raiz do repositório, crie `entrada.csv` em UTF-8:

```csv
cidade,temperatura
Brasilia,31
Curitiba,18
Recife,29
```

Crie `filtrar.gf`:

```gopherflow
source("entrada.csv")
|> filter(fn(linha) => linha.temperatura >= 25)
|> map(fn(linha) => {
    cidade: linha.cidade,
    fahrenheit: linha.temperatura * 9 / 5 + 32
})
|> sink("saida.csv");
```

Execute `go run ./cmd/gopherflow filtrar.gf` a partir da raiz. A CLI imprime `null`, o retorno de `sink`. O arquivo `saida.csv` fica assim:

```csv
cidade,fahrenheit
Brasilia,87.8
Recife,84.2
```

O filtro remove Curitiba. `map` constrói novos registros e descarta os metadados de colunas do `Stream` de origem; sem esses metadados, `sink` ordena os nomes de coluna alfabeticamente. Este exemplo pode ser executado tanto no PowerShell quanto em shells Unix; o comando `go run` é o mesmo. Para manter a cópia do projeto limpa, copie o exemplo para um diretório de estudo e execute um binário compilado lá, ou remova os arquivos temporários após o estudo.

## Como o CSV é interpretado

`source(path)` espera um CSV local em UTF-8, com ou sem BOM inicial. A primeira linha é o cabeçalho: os nomes precisam ser únicos e não vazios. Um arquivo vazio produz um `Stream` vazio. Células com números decimais finitos viram `Number`; outras células, inclusive vazias, viram `String`. Campos entre aspas podem conter quebras de linha.

`sink(data, path)` exige registros com os mesmos campos e valores escalares (`String`, `Number`, `Bool` ou `Null`). `Null` vira uma célula vazia. `filter`, `take` e cada grupo de `keyBy` preservam a ordem das colunas de origem; `map` e `flatMap` não preservam esse metadado. Para registros sem cabeçalho herdado, a saída usa a ordem alfabética dos nomes. Um stream vazio com cabeçalho produz apenas o cabeçalho.

A gravação prepara um arquivo temporário no diretório de destino e substitui o arquivo final após gerar o CSV com sucesso. Destinos existentes que não sejam arquivos regulares, como links simbólicos, são rejeitados. O tratamento de permissões do destino existente difere entre Linux e outros sistemas; veja a [especificação](https://github.com/gabrielcampellounb/gopherflow/blob/main/LANGUAGE.md#biblioteca-padr%C3%A3o-para-fluxo-de-dados).

!!! warning "Caminhos de arquivo"
    `source("entrada.csv")` e `sink("saida.csv")` usam o diretório **de onde o processo foi iniciado**, não a localização do arquivo `.gf`.
