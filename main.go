package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// cleanWord remove pontuação e converte para minúsculas.
func cleanWord(w string) string {
	w = strings.ToLower(w)
	var b strings.Builder
	for _, r := range w {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// readLines lê todas as linhas do arquivo e as retorna como slice.
func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

// countLines processa um conjunto de linhas e devolve um mapa parcial de frequências.
func countLines(lines []string) map[string]int {
	freq := make(map[string]int)
	for _, line := range lines {
		for _, token := range strings.Fields(line) {
			word := cleanWord(token)
			if len([]rune(word)) >= 3 {
				freq[word]++
			}
		}
	}
	return freq
}

// sequential executa a contagem de forma sequencial.
func sequential(lines []string) map[string]int {
	return countLines(lines)
}

// concurrent executa a contagem usando um pool de workers.
// O arquivo (já em memória como linhas) é dividido em chunks iguais,
// cada goroutine processa um chunk e envia seu mapa parcial pelo canal,
// e a goroutine principal combina os resultados.
func concurrent(lines []string, workers int) map[string]int {
	if workers < 1 {
		workers = 1
	}

	chunkSize := (len(lines) + workers - 1) / workers

	partials := make(chan map[string]int, workers)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		start := i * chunkSize
		if start >= len(lines) {
			break
		}
		end := start + chunkSize
		if end > len(lines) {
			end = len(lines)
		}

		wg.Add(1)
		go func(chunk []string) {
			defer wg.Done()
			partials <- countLines(chunk)
		}(lines[start:end])
	}

	// Fecha o canal quando todos os workers terminarem.
	go func() {
		wg.Wait()
		close(partials)
	}()

	// Combina mapas parciais no mapa final.
	result := make(map[string]int)
	for partial := range partials {
		for word, count := range partial {
			result[word] += count
		}
	}
	return result
}

// top20 retorna as 20 palavras mais frequentes em ordem decrescente.
func top20(freq map[string]int) []string {
	type pair struct {
		word  string
		count int
	}
	pairs := make([]pair, 0, len(freq))
	for w, c := range freq {
		pairs = append(pairs, pair{w, c})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].word < pairs[j].word
	})

	var words []string
	limit := 20
	if len(pairs) < limit {
		limit = len(pairs)
	}
	for _, p := range pairs[:limit] {
		words = append(words, fmt.Sprintf("%-20s %d", p.word, p.count))
	}
	return words
}

// mapsEqual verifica se dois mapas de frequência são idênticos.
func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: go run . <arquivo> [workers]")
		os.Exit(1)
	}

	path := os.Args[1]
	workers := 4
	if len(os.Args) >= 3 {
		n, err := strconv.Atoi(os.Args[2])
		if err != nil || n < 1 {
			fmt.Fprintln(os.Stderr, "workers deve ser um inteiro positivo")
			os.Exit(1)
		}
		workers = n
	}

	lines, err := readLines(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		os.Exit(1)
	}

	// --- Versão sequencial ---
	t0 := time.Now()
	freqSeq := sequential(lines)
	durSeq := time.Since(t0)

	// --- Versão concorrente ---
	t1 := time.Now()
	freqCon := concurrent(lines, workers)
	durCon := time.Since(t1)

	// --- Comparação ---
	equal := mapsEqual(freqSeq, freqCon)
	equalStr := "sim"
	if !equal {
		equalStr = "não"
	}

	fmt.Printf("Arquivo         : %s\n", path)
	fmt.Printf("Workers         : %d\n", workers)
	fmt.Printf("Linhas lidas    : %d\n", len(lines))
	fmt.Printf("Palavras únicas : %d\n", len(freqSeq))
	fmt.Println()
	fmt.Printf("Tempo sequencial  : %v\n", durSeq)
	fmt.Printf("Tempo concorrente : %v\n", durCon)
	fmt.Printf("Resultados iguais : %s\n", equalStr)
	fmt.Println()
	fmt.Println("Top 20 palavras:")
	for i, entry := range top20(freqSeq) {
		fmt.Printf("  %2d. %s\n", i+1, entry)
	}
}
