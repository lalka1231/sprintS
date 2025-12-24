package main

import (
	"testing"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements_Empty(t *testing.T) {
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("Для size=0 ожидался пустой слайс а получили длину %d", len(result))
	}
	result = generateRandomElements(-5)
	if len(result) != 0 {
		t.Errorf("Для отрицательного size ожидался пустой слайс а получили длину %d", len(result))
	}
}
func TestGenerateRandomElements_Size(t *testing.T) {
	sizes := []int{1, 10, 100, 1000}
	for _, size := range sizes {
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("Для size=%d: ожидалась длина %d, получили %d",
				size, size, len(result))
		}
	}
}
func TestGenerateRandomElements_Range(t *testing.T) {
	result := generateRandomElements(100)

	for i, num := range result {

		if num < 0 {
			t.Errorf("Число [%d] = %d - отрицательное!", i, num)
		}
		if num >= 1_000_000 {
			t.Errorf("Число [%d] = %d больше или равно 1_000_000!", i, num)
		}
	}
}
func TestMaximum_Empty(t *testing.T) {
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("Для пустого слайса ожидалось 0, получили %d", result)
	}
}
func TestMaximum_Single(t *testing.T) {
	result := maximum([]int{67})
	if result != 67 {
		t.Errorf("Для [67] ожидалось 67, получили %d", result)
	}
	result = maximum([]int{-52})
	if result != -52 {
		t.Errorf("Для [-52] ожидалось -52, получили %d", result)
	}
	result = maximum([]int{0})
	if result != 0 {
		t.Errorf("Для [0] ожидалось 0, получили %d", result)
	}
}
func TestMaximum_Normal(t *testing.T) {
	result := maximum([]int{8, 6, 4, 2})
	if result != 8 {
		t.Errorf("Для [8, 6, 4, 2] ожидалось 8, получили %d", result)
	}
}
func TestMaxChunks(t *testing.T) {
	result := maxChunks([]int{})
	if result != 0 {
		t.Errorf("maxChunks: для пустого слайса ожидалось 0, получили %d", result)
	}
	result = maxChunks([]int{42})
	if result != 42 {
		t.Errorf("maxChunks: для [42] ожидалось 42, получили %d", result)
	}
	data := []int{1, 5, 3, 9, 2, 8, 4, 7, 6, 10}
	max1 := maximum(data)
	max2 := maxChunks(data)
	if max1 != max2 {
		t.Errorf("НЕСОСТЫКОВОЧКА! maximum() = %d, maxChunks() = %d для данных %v",
			max1, max2, data)
	}
	bigData := generateRandomElements(1000)
	max1 = maximum(bigData)
	max2 = maxChunks(bigData)
	if max1 != max2 {
		t.Errorf("Для 1000 сгенерированных чисел: maximum=%d, maxChunks=%d", max1, max2)
	}
}
