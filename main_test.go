package main

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

// Тестируем generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
	        name string
		size int
	}{
	        {"size 0", 0},
		{"size negative", -5},
		{"size 1", 1},
		{"size 100", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if tt.size <= 0 {
				assert.Nil(t, result)
			} else {
				assert.Len(t, result, tt.size)
				// Проверяем, что все элементы > 0
				for _, v := range result {
					assert.Greater(t, v, 0)
				}
			}
		})
	}
}
// Тестируем maximum
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"normal", []int{1, 2, 3, 4, 5}, 5},
		{"max at start", []int{5, 4, 3, 2, 1}, 5},
		{"duplicates", []int{3, 7, 2, 7, 1}, 7},
		{"all equal", []int{100, 100, 100}, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, maximum(tt.input))
		})
	}
}

// Тесты для maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"normal", []int{1, 2, 3, 4, 5}, 5},
		{"max at start", []int{5, 4, 3, 2, 1}, 5},
		{"duplicates", []int{3, 7, 2, 7, 1}, 7},
		{"all equal", []int{100, 100, 100}, 100},
		{"slice size 8", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"slice size 9", []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 9},
		{"large slice", func() []int {
			large := make([]int, 1000)
			for i := 0; i < 1000; i++ {
				large[i] = i + 1
			}
			return large
		}(), 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, maxChunks(tt.input))
		})
	}
}