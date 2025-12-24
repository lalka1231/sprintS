package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// как я понял табличный вариант должен быть таким ?
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"size = 0", 0, 0},
		{"size = -5", -5, 0},
		{"size = 1", 1, 1},
		{"size = 10", 10, 10},
		{"size = 100", 100, 100},
		{"size = 1000", 1000, 1000},
	}

	for _, PePe := range tests {
		t.Run(PePe.name, func(t *testing.T) {
			got := generateRandomElements(PePe.size)
			assert.Equal(t, PePe.wantLen, len(got), "Длина слайса не совпадает")

			if PePe.size > 0 {
				for _, num := range got {
					assert.GreaterOrEqual(t, num, 0, "Число должно быть >= 0")
					assert.Less(t, num, 1_000_000_000, "Число должно быть < 1_000_000_000")
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"несколько элементов 1", []int{1, 2, 3, 4, 5}, 5},
		{"несколько элементов 2", []int{5, 4, 3, 2, 1}, 5},
		{"несколько элементов 3", []int{1, 5, 3, 9, 2}, 9},
		{"отрицательные", []int{-10, -5, -1, -20}, -1},
		{"смешанные", []int{-5, 0, 10, -3, 7}, 10},
		{"одинаковые", []int{7, 7, 7, 7}, 7},
		{"макс в начале", []int{100, 1, 2, 3}, 100},
		{"макс в конце", []int{1, 2, 3, 100}, 100},
	}

	for _, PePe := range tests {
		t.Run(PePe.name, func(t *testing.T) {
			got := maximum(PePe.data)
			assert.Equal(t, PePe.want, got,
				"maximum(%v) = %d, ожидалось %d", PePe.data, got, PePe.want)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"маленький массив 1", []int{1, 5, 3, 9, 2}, 9},
		{"маленький массив 2", []int{10, 20, 30, 40, 50}, 50},
	}

	for _, PePe := range tests {
		t.Run(PePe.name, func(t *testing.T) {
			got := maxChunks(PePe.data)
			assert.Equal(t, PePe.want, got,
				"maxChunks(%v) = %d, ожидалось %d", PePe.data, got, PePe.want)
		})
	}
	t.Run("совпадение с maximum", func(t *testing.T) {
		testCases := []struct {
			name string
			data []int
		}{
			{"случай 1", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
			{"случай 2", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}},
			{"случай 3", generateRandomElements(100)},
		}

		for _, Gorge := range testCases {
			t.Run(Gorge.name, func(t *testing.T) {
				max1 := maximum(Gorge.data)
				max2 := maxChunks(Gorge.data)
				assert.Equal(t, max1, max2,
					"Для данных %v: maximum() = %d, maxChunks() = %d (должны совпадать)",
					Gorge.data, max1, max2)
			})
		}
	})
}
