# Exemplos

## Aproximação de π com workers

O programa [`pi_workers.gf`](./pi_workers.gf) aproxima π pela série de
Nilakantha. As 64 parcelas da série são cálculos puros e independentes; por
isso, com limite quatro, o avaliador divide a lista em quatro blocos de 16 itens
e entrega os blocos ao pool de workers. A soma final feita por `reduce` ocorre
depois e permanece sequencial.

A série começa com `3 + 4/(2×3×4) - 4/(4×5×6) + ...`; cada parcela pode ser
calculada sem depender das demais.

GopherFlow não possui uma palavra-chave `worker`: o agendamento é automático.
Cada parcela declara seu próprio `n` para ser fechada e não virar um literal
durante a otimização.

### Roteiro para gravar a demonstração

Compile primeiro, para que o tempo de compilação não apareça no vídeo:

```sh
go build -o gopherflow ./cmd/gopherflow
```

Mostre a execução limitada a um worker:

```sh
GOMAXPROCS=1 ./gopherflow --trace-workers examples/pi_workers.gf
```

```text
[workers] lote com 64 itens: execução sequencial (limite de workers: 1)
{aproximacao_de_pi: 3.1415917435266576, termos: 64}
```

Em seguida, execute o mesmo programa com quatro workers:

```sh
GOMAXPROCS=4 ./gopherflow --trace-workers examples/pi_workers.gf
```

```text
[workers] lote: 64 itens, 64 não literais, 4 blocos; pool com 4 workers
[workers] bloco 1/4: itens 1..16
[workers] bloco 2/4: itens 17..32
[workers] bloco 3/4: itens 33..48
[workers] bloco 4/4: itens 49..64
[workers] lote concluído; ordem original preservada
{aproximacao_de_pi: 3.1415917435266576, termos: 64}
```

O trace mostra a divisão realmente usada pelo agendador; ele não insere pausas
artificiais nem pretende medir ganho de desempenho. O resultado é idêntico nas
duas execuções porque a coleta preserva a ordem original. Consulte os
[critérios e limites do agendador](../docs/implementacao/concorrencia.md).
