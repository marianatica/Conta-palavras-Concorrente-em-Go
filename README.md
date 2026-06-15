# Conta-palavras Concorrente em Go

Conta a frequência de palavras em um arquivo texto em duas versões: sequencial e concorrente.

## Como executar

### Pré-requisitos

- Go 1.18 ou superior instalado

### Baixar o dataset

```bash
curl -L -o AChristmasCarol_CharlesDickens_English.txt \
  https://raw.githubusercontent.com/FilipeLopesPires/LargeText-WordCount/main/datasets/AChristmasCarol_CharlesDickens/AChristmasCarol_CharlesDickens_English.txt
```

### Execução padrão (4 workers)

```bash
go run . AChristmasCarol_CharlesDickens_English.txt
```

### Execução com número personalizado de workers

```bash
go run . AChristmasCarol_CharlesDickens_English.txt 8
```

### Saída esperada

```
Arquivo         : AChristmasCarol_CharlesDickens_English.txt
Workers         : 4
Linhas lidas    : 3454
Palavras únicas : 4489

Tempo sequencial  : 9.6ms
Tempo concorrente : 14.3ms
Resultados iguais : sim

Top 20 palavras (versão sequencial):
   1. the                  1622
   2. and                  1072
   ...
```

---

## Estratégia concorrente utilizada

**Worker pool com divisão de linhas e canais de resultado.**

O arquivo é lido integralmente para memória como um slice de linhas (`[]string`). Esse slice é então dividido em `N` chunks de tamanho aproximadamente igual, um por goroutine. Cada goroutine processa seu chunk de forma independente, produz um mapa parcial de frequências (`map[string]int`) e o envia por um canal com buffer. A goroutine principal (main) consome esse canal e faz a redução (merge) somando as contagens parciais no mapa final.

---

## Como o trabalho foi dividido

1. **Leitura do arquivo** – feita uma única vez, de forma sequencial, antes de ambas as versões.
2. **Divisão em chunks** – o slice de linhas é fatiado em `workers` partes iguais:
   ```
   chunkSize = ceil(totalLinhas / workers)
   ```
3. **Processamento paralelo** – cada goroutine chama `countLines(chunk)`, que itera sobre as linhas do seu chunk, tokeniza, limpa e conta as palavras.
4. **Coleta via canal** – os mapas parciais são enviados pelo canal `partials chan map[string]int` com buffer `workers`.
5. **Merge** – o loop `for partial := range partials` soma os valores no mapa final.

---

## Como os resultados parciais foram combinados

Cada mapa parcial `partial` é mesclado no mapa `result` com:

```go
for word, count := range partial {
    result[word] += count
}
```

Como a combinação é feita por uma única goroutine (a main), não há condição de corrida no mapa final.

---

## Como a correção foi verificada

A função `mapsEqual(a, b map[string]int) bool` compara os dois mapas completos:

1. Verifica se têm o mesmo número de chaves.
2. Para cada palavra em `a`, verifica se existe em `b` com a mesma contagem.

Isso garante que **todas** as palavras e suas frequências são idênticas nas duas versões — não apenas o Top 20.

---

## Como o tempo de execução foi medido

```go
// Sequencial
t0 := time.Now()
freqSeq := sequential(lines)
durSeq := time.Since(t0)

// Concorrente
t1 := time.Now()
freqCon := concurrent(lines, workers)
durCon := time.Since(t1)
```

A leitura do arquivo é feita antes de ambas as medições para que o tempo de I/O não interfira na comparação.

---

## Versão concorrente foi mais rápida?

Nos testes realizados com o dataset *A Christmas Carol* (~3 454 linhas, ~4 489 palavras únicas), a versão concorrente com 4 workers foi **ligeiramente mais lenta** que a versão sequencial:

| Versão        | Tempo típico |
|---------------|-------------|
| Sequencial    | ~9–10 ms    |
| Concorrente   | ~13–15 ms   |

Isso é esperado para arquivos pequenos: o overhead de criar goroutines, sincronizar com `sync.WaitGroup` e fazer o merge dos mapas parciais supera o ganho de paralelismo. Para arquivos muito maiores (dezenas de MB) ou máquinas com muitos núcleos, a versão concorrente tende a superar a sequencial.

---

## Dificuldades encontradas

- **Condição de corrida no mapa combinado**: mapas em Go não são seguros para escrita concorrente. A solução foi fazer o merge no loop da goroutine principal, eliminando a necessidade de mutex.
- **Divisão de chunks por linhas vs. bytes**: dividir por bytes exigiria cuidado com tokens que cruzam fronteiras de chunk. Dividir por linhas completas é mais simples e correto.
- **Overhead em arquivos pequenos**: confirmar empiricamente que a concorrência só compensa acima de determinado volume de dados.
