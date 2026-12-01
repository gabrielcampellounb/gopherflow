# GopherFlow

**GopherFlow** é uma linguagem experimental, funcional e dinamicamente tipada para transformar dados. O interpretador, escrito em **Go**, lê um programa `.gf`, constrói uma árvore sintática e avalia sua expressão principal. O projeto foi desenvolvido na disciplina de Linguagens de Programação da Universidade de Brasília (UnB).

**Documentação completa:** [site MkDocs Material](https://luidgivarela.github.io/gopherflow-docs/) · [repositório da documentação](https://github.com/LuidgiVarela/gopherflow-docs).

O objetivo é tornar explícita a composição de operações como filtrar, transformar e agregar registros, sem exigir que cada processamento seja escrito como um programa Go. O escopo previsto para o trabalho final foi concluído e testado. GopherFlow permanece um projeto acadêmico experimental, sem pretensão de ser uma plataforma de produção ou de processamento distribuído.

## Funcionalidades implementadas

- Vínculos imutáveis, funções de primeira classe, closures, recursão e condicionais.
- `Number`, `String`, `Bool`, `Null`, listas, registros e streams internos da biblioteca.
- Operadores aritméticos, relacionais, de igualdade e lógicos, com curto-circuito em `and` e `or`.
- Composição com `|>` e as operações `source`, `map`, `filter`, `flatMap`, `take`, `keyBy`, `reduce`, `forEach` e `sink`.
- Leitura e gravação de CSV, otimização da AST e avaliação concorrente de itens independentes elegíveis.
- Diagnósticos de análise com linha e coluna e suíte automatizada de testes.

```gopherflow
let temperaturas = [18, 24, 31] in
    temperaturas
    |> filter(fn(t) => t >= 20)
    |> map(fn(t) => t * 1.8 + 32)
    |> reduce(0, fn(soma, t) => soma + t);
```

O programa acima produz `163` (a soma de `75.2` e `87.8`).

## Requisitos e execução

- [Go 1.27](https://go.dev/dl/) ou versão compatível com o `go.mod`.
- Git para obter o repositório. `make` é opcional e usado apenas nos atalhos do `Makefile`.
- Nenhuma dependência Go externa é necessária para compilar o interpretador.

No **Windows (PowerShell)**, a partir da raiz do repositório:

```powershell
go build -o gopherflow.exe ./cmd/gopherflow
.\gopherflow.exe examples/hello.gf
```

No **Linux ou macOS**:

```sh
go build -o gopherflow ./cmd/gopherflow
./gopherflow examples/hello.gf
```

Em qualquer sistema, também é possível executar sem criar binário na raiz:

```sh
go run ./cmd/gopherflow examples/hello.gf
```

A saída do exemplo é `"Olá, mundo"`. A CLI aceita **um arquivo por execução** e a opção `--trace-workers` antes do arquivo para exibir o plano de concorrência. Sem argumento, avalia `null`. Os caminhos usados por `source` e `sink` são relativos ao diretório de trabalho do processo. Veja a [demonstração de aproximação de π com workers](examples/README.md).

## Exemplo de CSV

Crie `entrada.csv` na raiz do projeto:

```csv
cidade,temperatura
Brasilia,31
Curitiba,18
Recife,29
```

Crie `filtrar.gf` no mesmo diretório:

```gopherflow
source("entrada.csv")
|> filter(fn(linha) => linha.temperatura >= 25)
|> map(fn(linha) => {cidade: linha.cidade, fahrenheit: linha.temperatura * 9 / 5 + 32})
|> sink("saida.csv");
```

Execute `go run ./cmd/gopherflow filtrar.gf`. A CLI imprime `null`, pois esse é o retorno de `sink`. O arquivo `saida.csv` contém:

```csv
cidade,fahrenheit
Brasilia,87.8
Recife,84.2
```

`source` interpreta células numéricas finitas como `Number`; `map` cria novos registros, e `sink` ordena as colunas por nome quando não há metadados de cabeçalho de origem. Para executar o exemplo sem criar arquivos de estudo na raiz, use uma pasta temporária e um binário compilado do projeto; veja o [tutorial de CSV](docs/dados/pipelines.md).

## Como o interpretador é organizado

`cmd/gopherflow` coordena leitura, análise, avaliação e saída. Em `internal/`, `token` define os símbolos e posições; `lexer` os reconhece; `parser` produz a `ast`; `evaluator` executa a árvore, otimiza e agenda lotes elegíveis; `runtime` representa valores e ambientes; `stdlib` implementa os fluxos e CSV. Veja a [arquitetura detalhada](docs/implementacao/arquitetura.md).

## Testes e limites

```sh
go test ./...
go vet ./...
```

O projeto também possui testes de regressão, fuzzing, concorrência e CLI; o [guia de validação](docs/TESTING.md) descreve como executá-los. Os streams da biblioteca padrão são **materializados em memória** e os estágios de dataflow executam **em sequência**. A concorrência disponível atua apenas em lotes de expressões independentes da AST. Não há REPL, playground ou execução distribuída. Veja [limitações e caminhos futuros](docs/qualidade/limitacoes.md).

## Documentação

A [documentação publicada](https://luidgivarela.github.io/gopherflow-docs/) é a referência principal para aprender a linguagem e estudar o interpretador. Os arquivos do site estão no [repositório da documentação](https://github.com/LuidgiVarela/gopherflow-docs); os links abaixo também permitem consultar as fontes Markdown neste repositório.

- [Índice navegável](docs/index.md) e [primeiros passos](docs/comecando.md).
- [Tutorial da linguagem](docs/tutorial.md), [referência das operações](docs/dados/biblioteca.md) e [arquitetura](docs/implementacao/arquitetura.md).
- [Especificação completa da linguagem](LANGUAGE.md), [validação](docs/TESTING.md) e [guia de estudo em PDF](docs/GopherFlow-guia-de-estudo.pdf), produzido em uma revisão anterior.
- [Como gerar o site HTML com MkDocs](docs/site.md).

## Integrantes e contribuições

**Luidgi Varela Carneiro** implementou operadores e condicionais e participou da organização da documentação. **Gabriel Campello D'Albuquerque Lima** trabalhou no núcleo do interpretador, no processamento de dados e CSV, na otimização, na concorrência e na integração do projeto. **Marcello da Silva Mangueira** desenvolveu funções, chamadas de funções e listas, com testes e revisões dessas implementações. As matrículas e a descrição das atividades de cada integrante estão na [página de contribuições](docs/contribuicoes.md).
