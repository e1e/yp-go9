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

var wg sync.WaitGroup
var mu sync.Mutex

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return make([]int, 0)
	}

	rnd := rand.NewSource(time.Now().Unix())
	data := make([]int, 0, size)
	for i := 0; i < size; i++ {
		data = append(data, int(rnd.Int63()))
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	maxSlice := make([]int, 0, CHUNKS)
	chunkLen := len(data) / CHUNKS

	if chunkLen == 0 {
		return maximum(data)
	}

	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		index := i * chunkLen
		chunk := data[index : index+chunkLen]

		if i == CHUNKS-1 {
			chunk = append(chunk, data[index+chunkLen:]...)
		}

		go func(chunk []int) {
			defer wg.Done()
			mu.Lock()
			maxSlice = append(maxSlice, maximum(chunk))
			mu.Unlock()
		}(chunk)
	}
	wg.Wait()

	return maximum(maxSlice)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
