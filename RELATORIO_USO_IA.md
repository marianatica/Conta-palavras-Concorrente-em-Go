# Relatório de Uso de IA

## Ferramenta utilizada

| Campo       | Valor                                              |
|-------------|----------------------------------------------------|
| Ferramenta  | Claude Code (CLI / Desktop App)                    |
| Provedor    | Anthropic                                          |
| Modelo      | claude-sonnet-4-6                                  |
| Ambiente    | Windows 11 Pro 10.0.26200 — PowerShell             |
| Data de uso | 2026-06-15                                         |

---

## Passos realizados com auxílio da IA

### 1. Definição da estrutura do projeto
A IA foi apresentada ao enunciado da atividade e propôs a criação de um único arquivo `main.go` contendo:
- função `cleanWord` para normalização;
- função `readLines` para leitura do arquivo;
- função `countLines` compartilhada entre as duas versões;
- função `sequential` (versão sem concorrência);
- função `concurrent` (worker pool com goroutines e canal);
- função `mapsEqual` para comparação completa dos mapas;
- função `top20` para ordenação e exibição dos resultados;
- função `main` com medição de tempo e saída formatada.

### 2. Geração do código-fonte
A IA gerou o arquivo `main.go` completo em uma única interação, incorporando todos os requisitos do enunciado:
- remoção de pontuação via `unicode.IsLetter / IsDigit`;
- filtragem de palavras com menos de 3 caracteres (em runes, para suporte a UTF-8);
- divisão do slice de linhas em chunks por número de workers;
- envio dos mapas parciais por canal com buffer;
- merge sequencial dos parciais para evitar condição de corrida;
- medição com `time.Now()` / `time.Since()`.

### 3. Download do dataset e execução
A IA auxiliou na adaptação do comando de download para PowerShell (`Invoke-WebRequest`) já que `curl -L` não está disponível nativamente no Windows PowerShell 5.1.

A IA executou o programa e validou a saída:
```
Resultados iguais : sim
```

### 4. Elaboração do README.md
A IA redigiu o `README.md` completo cobrindo todos os itens exigidos pelo enunciado: instruções de execução, estratégia concorrente, divisão do trabalho, combinação de resultados parciais, verificação de correção, medição de tempo, análise de desempenho e dificuldades encontradas.

### 5. Elaboração deste relatório
A IA gerou este documento de relato de uso.

---

## O que foi feito manualmente

- Leitura e interpretação do enunciado.
- Aprovação de cada chamada de ferramenta (escrita de arquivo, execução de comandos) via interface do Claude Code Desktop.

---

## Observações

- Todo o código foi gerado e testado dentro da mesma sessão de conversa.
- A IA não consultou fontes externas além da URL do dataset fornecida no enunciado.
- O código gerado é original; não foram copiados trechos de projetos de terceiros.
