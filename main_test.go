package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	samples := []struct {
		name string
		size int
		want int
	}{
		{"положительное количество", 12, 12},
		{"нулевое количество", 0, 0},
		{"единичное количество", 1, 1},
		{"отрицательное количество", -12, 0},
	}

	for _, sample := range samples {
		result := generateRandomElements(sample.size)

		assert.Equal(t, sample.want, len(result), "%s: передан ожидаемый размер %d, полученный размер %d", sample.name, sample.want, len(result))

		for _, number := range result {
			assert.Greater(t, number, 0, "в слайсе есть неположительные числа")
		}
	}
}

func TestMaximum(t *testing.T) {
	samples := []struct {
		name  string
		input []int
		want  int
	}{
		{
			name:  "пустой слайс",
			input: []int{},
			want:  0,
		},
		{
			name:  "один элемент",
			input: []int{5},
			want:  5,
		},
		{
			name:  "много элементов",
			input: []int{1, 7, 3, 10, 2},
			want:  10,
		},
		{
			name:  "все одинаковые элементы",
			input: []int{4, 4, 4, 4},
			want:  4,
		},
		{
			name:  "первый элемент наибольший",
			input: []int{200, 4, 4, 4},
			want:  200,
		},
	}

	for _, sample := range samples {

		result := maximum(sample.input)

		assert.Equal(t, sample.want, result, "%s: передан ожидалось %d, получен %d", sample.name, sample.want, result)

	}
}

func TestMaxChunks(t *testing.T) {
	samples := []struct {
		name  string
		input []int
		want  int
	}{
		{
			name:  "пустой слайс",
			input: []int{},
			want:  0,
		},
		{
			name:  "короткий слайс меньше 8",
			input: []int{2, 9, 1},
			want:  9,
		},
		{
			name:  "большой слайс больше 8",
			input: []int{1, 5, 3, 7, 8, 10, 2, 6, 15, 4, 12},
			want:  15,
		},
		{
			name:  "слайс размера 8",
			input: []int{1, 5, 3, 7, 8, 10, 2, 6},
			want:  10,
		},
		{
			name:  "единичный слайс",
			input: []int{3},
			want:  3,
		},
		{
			name:  "слайс размера кратного 8",
			input: []int{1, 5, 3, 7, 8, 10, 2, 6, 15, 4, 12, 17, 34, 52, 1, 5},
			want:  52,
		},
		{
			name:  "слайс размера некратного 8",
			input: []int{1, 5, 3, 7, 8, 10, 2, 6, 15, 4, 12, 17, 34, 52, 1, 5, 49, 67},
			want:  67,
		},
	}

	for _, sample := range samples {

		result := maxChunks(sample.input)

		assert.Equal(t, sample.want, result, "%s: передан ожидалось %d, получен %d", sample.name, sample.want, result)

	}
}
