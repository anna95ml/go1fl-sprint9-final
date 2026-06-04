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
	if size <= 0 {
		return []int{}
	}

	numbers := make([]int, size)
	//слайс целых положительных чисел
	for i := range numbers {
		numbers[i] = rand.Intn(1000000) + 1
	}

	return numbers
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxNumber := data[0]

	for _, number := range data[1:] {
		if number > maxNumber {
			maxNumber = number
		}
	}

	return maxNumber
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}
	//Чтобы вычислить размер среза, нужно длину вашего слайса разделить на количество частей — их 8.
	chunkSize := len(data) / CHUNKS
	// слайс с максимумами из срезов
	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		//начальный индекс среза
		start := i * chunkSize
		//конечный индекс среза
		end := start + chunkSize

		// последняя часть получает остаток элементов.
		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)

		go func(index int, chunk []int) {
			defer wg.Done()
			maxValues[index] = maximum(chunk)
		}(i, data[start:end])
	}
	wg.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	numbers := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(numbers)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(numbers)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	//Для расчёта времени выполнения обоих вариантов нахождения максимальных значений используйте функции из пакета time.
	//Время нахождения максимумов измеряйте в Микросекундах.
	//Программа должна обрабатывать все крайние случаи.

}
