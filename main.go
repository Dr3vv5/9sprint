package main

import (
	"fmt"
	"math"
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
	if size < 0 {
		panic("generateRandomElements: size cannot be negative")
	}
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	data := make([]int, size)

	for i := 0; i < size; i++ {
		data[i] = r.Intn(1000)
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return math.MinInt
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
	chunksMaxes := make([]int, CHUNKS)
	var wg sync.WaitGroup
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		chunkSize := len(data) / CHUNKS
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}
		go func(s int, e int, idx int, results []int) {
			defer wg.Done()
			slice := data[s:e]
			localMax := maximum(slice)
			results[idx] = localMax
		}(start, end, i, chunksMaxes)
	}
	wg.Wait()
	return maximum(chunksMaxes)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
