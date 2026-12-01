# Instalação e execução

## Preparar o ambiente

Instale [Go 1.27](https://go.dev/dl/) ou uma versão que aceite a diretiva do [`go.mod`](https://github.com/gabrielcampellounb/gopherflow/blob/main/go.mod). Confirme com `go version`. Git é necessário se você ainda vai obter o código. O interpretador usa apenas a biblioteca padrão do Go; `make` é opcional.

Se o repositório ainda não estiver no computador:

```sh
git clone https://github.com/gabrielcampellounb/gopherflow.git
cd gopherflow
```

Se já estiver clonado, entre na pasta existente. Os comandos abaixo partem da **raiz do repositório**.

## Windows (PowerShell)

```powershell
go build -o gopherflow.exe ./cmd/gopherflow
.\gopherflow.exe examples/hello.gf
```

## Linux e macOS

```sh
go build -o gopherflow ./cmd/gopherflow
./gopherflow examples/hello.gf
```

Em ambos os casos, a saída é `"Olá, mundo"`. Também é possível usar `go run ./cmd/gopherflow examples/hello.gf` sem gerar um executável na raiz.

## Seu primeiro arquivo

Salve este conteúdo como `primeiro.gf` na raiz do projeto:

```gopherflow
let nome = "GopherFlow" in
    if 3 > 2 then nome else "erro";
```

Execute `go run ./cmd/gopherflow primeiro.gf`. A saída é `"GopherFlow"`. A CLI aceita apenas um arquivo por invocação e a opção `--trace-workers` antes dele. Sem arquivo, avalia `null`; com mais de um argumento, informa o uso e retorna código 2. Para ver a concorrência em ação, use o [exemplo de aproximação de π](https://github.com/gabrielcampellounb/gopherflow/tree/main/examples).

Os arquivos de entrada e saída citados dentro de `source("...")` e `sink("...")` são resolvidos a partir do **diretório de trabalho do processo**, não da pasta em que está o `.gf`. Essa distinção importa ao [processar CSV](dados/pipelines.md).

## Próximo passo

Siga o [tutorial](tutorial.md) para conhecer valores e funções, ou consulte [como gerar o site](site.md) para ler esta documentação localmente.
