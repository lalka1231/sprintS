package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return []int{}
	}
	randCH := rand.NewSource(time.Now().UnixNano())
	r := rand.New(randCH)
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = r.Intn(1_000_000_000)
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	maxValues := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(chunkIndex int, chunk []int) {
			defer wg.Done()
			maxValues[chunkIndex] = maximum(chunk)
		}(i, data[start:end])
	}

	wg.Wait()
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	start := time.Now()
	data := generateRandomElements(SIZE)
	Time := time.Since(start)
	fmt.Printf("Время генерации: %v\n", Time)

	fmt.Println("\nИщем максимальное значение в один поток")
	start = time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\n", max)
	fmt.Printf("Время поиска: %d микросекунд\n", elapsed)

	fmt.Printf("\nИщем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\n", max)
	fmt.Printf("Время поиска: %d микросекунд\n", elapsed)
}
