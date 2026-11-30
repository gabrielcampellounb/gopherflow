# Go como linguagem de implementação

**Go** implementa a CLI e os pacotes do interpretador. **GopherFlow** é a linguagem executada pelo interpretador. Um arquivo `.gf` não é código Go e não é compilado pelo `go build`; a CLI o lê e avalia em tempo de execução.

## Justificativa técnica observável no projeto

O módulo declara Go 1.27 e o código de produção usa a biblioteca padrão. Pacotes como `encoding/csv`, `bufio`, `os`, `strconv` e `sync` sustentam leitura de dados, análise e agendamento. Os módulos e a CLI permitem compilar um executável por sistema. Goroutines, canais e `sync.WaitGroup` dão suporte ao pool que avalia lotes elegíveis da AST.

A divisão em pacotes `token`, `lexer`, `parser`, `ast`, `evaluator`, `runtime` e `stdlib` torna visível a passagem entre fases. Interfaces pequenas, como `runtime.Value` e `runtime.FunctionInvoker`, permitem representar tipos da linguagem e invocar callbacks sem circularidade entre pacotes. Erros retornados explicitamente ajudam a distinguir falhas léxicas, sintáticas, de tipo e de execução.

Esses pontos são uma **justificativa técnica inferida da implementação**, não uma declaração documentada dos autores sobre a decisão original. O grupo deve confirmar a motivação histórica se ela for exigida na apresentação.

## Compromissos da escolha

GopherFlow é dinamicamente tipada, enquanto o código Go é estaticamente tipado: o interpretador usa uma interface de valores e verificações de tipo em tempo de execução. A representação de `Number` usa `float64`, com suas limitações numéricas. Registros usam mapas Go; a formatação ordena as chaves para uma saída estável. A concorrência exige prova conservadora de pureza dos itens, pois callbacks e arquivos podem ter efeitos observáveis.

Veja a [arquitetura](arquitetura.md) e os [limites atuais](../qualidade/limitacoes.md).
