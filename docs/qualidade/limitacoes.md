# Limitações e possibilidades futuras

Esta página descreve **limites da implementação atual**. As sugestões ao fim são possibilidades para discussão do grupo, não funcionalidades prometidas.

## Limitações confirmadas

- A CLI processa um arquivo por execução; não oferece REPL nem playground web.
- O programa possui uma expressão principal, precedida opcionalmente por definições `def`. Não há atribuição destrutiva nem anotações estáticas de tipo.
- Os streams de dataflow são materializados em memória e seus estágios executam em sequência. Arquivos grandes podem, portanto, exigir memória proporcional aos dados lidos e aos resultados intermediários.
- A concorrência atinge apenas lotes de valores de listas e registros que passem pelos critérios conservadores de pureza e tamanho. Ela não paraleliza automaticamente chamadas, callbacks, etapas de CSV ou qualquer pipeline inteiro.
- Números são baseados em `float64`; cálculos decimais podem refletir arredondamento de ponto flutuante.
- O parser limita aninhamento sintático e profundidade da AST; chamadas de função ativas também têm limite de 1.024.
- `source` e `sink` trabalham com CSV local. Caminhos são relativos ao diretório de trabalho, e a CLI não oferece seleção de formato ou de codificação por parâmetro.
- A validação de UTF-8 do código-fonte não rejeita bytes inválidos dentro de literais `String`; a saída da CLI representa esses bytes com escapes.
- Os pacotes `internal` são detalhes de implementação, sem API pública estável para terceiros.

## Possibilidades para investigação

Com validação de requisitos, testes e medição, o grupo poderia estudar processamento incremental de streams, paralelismo entre estágios seguros, melhores mensagens de diagnóstico, mais formatos de dados ou uma experiência interativa. Cada proposta exigiria preservar as regras atuais de ordem, erros e efeitos observáveis; nenhuma delas está implementada aqui.

Consulte a [arquitetura](../implementacao/arquitetura.md) e a [concorrência](../implementacao/concorrencia.md) para localizar os pontos do código envolvidos.
