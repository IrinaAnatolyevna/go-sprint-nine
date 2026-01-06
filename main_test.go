package main

import (
	"testing"
)

// Тестируем generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size int
	}{
		{size: 0},   // пустой слайс
		{size: 1},   // один элемент
		{size: 10},  // десять элементов
		{size: 100}, // сто элементов
	}

	for _, tt := range tests {
		result := generateRandomElements(tt.size)
		if len(result) != tt.size {
			t.Errorf("generateRandomElements(%d) вернул слайс длиной %d, ожидалось %d", tt.size, len(result), tt.size)
		}
		// Проверяем, что все элементы положительные
		for _, v := range result {
			if v <= 0 {
				t.Errorf("generateRandomElements(%d) вернул неположительное значение %d", tt.size, v)
			}
		}
	}
}

// Тестируем maximum
func TestMaximum(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{input: []int{}, expected: 0},                // пустой слайс
		{input: []int{12}, expected: 12},             // один элемент
		{input: []int{1, 2, 3, 4, 5}, expected: 5},   // обычный случай
		{input: []int{5, 4, 3, 2, 1}, expected: 5},   // максимум в начале
		{input: []int{6, 9, 5, 9, 4}, expected: 9},   // несколько максимумов
		{input: []int{100, 100, 100}, expected: 100}, // все элементы одинаковы
	}

	for _, tt := range tests {
		result := maximum(tt.input)
		if result != tt.expected {
			t.Errorf("maximum(%v) = %d, ожидалось %d", tt.input, result, tt.expected)
		}
	}
}

// Тестируем maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{input: []int{}, expected: 0},                // пустой слайс
		{input: []int{12}, expected: 12},             // один элемент
		{input: []int{1, 2, 3, 4, 5}, expected: 5},   // обычный случай
		{input: []int{5, 4, 3, 2, 1}, expected: 5},   // максимум в начале
		{input: []int{6, 9, 5, 9, 4}, expected: 9},   // несколько максимумов
		{input: []int{100, 100, 100}, expected: 100}, // все элементы одинаковы
	}

	for _, tt := range tests {
		result := maxChunks(tt.input)
		if result != tt.expected {
			t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.input, result, tt.expected)
		}
	}

	// Дополнительно проверяем работу на больших слайсах
	large := make([]int, 1000)
	for i := 0; i < 1000; i++ {
		large[i] = i + 1 // максимум будет 1000
	}
	result := maxChunks(large)
	if result != 1000 {
		t.Errorf("maxChunks(large) = %d, ожидалось %d", result, 1000)
	}
}

