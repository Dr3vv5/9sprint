package main

import (
	"math"
	"testing"
)

func TestGenerateRandomElements_Length(t *testing.T) {
	size := 1000
	data := generateRandomElements(size)

	if len(data) != size {
		t.Errorf("Expected length %d, got %d", size, len(data))
	}
}

func TestGenerateRandomElements_Range(t *testing.T) {
	size := 1000
	data := generateRandomElements(size)

	for i, val := range data {
		if val < 0 || val >= 1000 {
			t.Errorf("Element at index %d is out of range [0, 999): %d", i, val)
		}
	}
}

func TestGenerateRandomElements_NegativeSize(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for negative size, but none occurred")
		}
	}()

	// Эта строка должна вызвать панику
	generateRandomElements(-1)

	// Если код дошел сюда, значит паники не было, а должна была быть
	t.Error("Function did not panic for negative size")
}

// TestGenerateRandomElements_ZeroSize проверяет поведение при размере 0
func TestGenerateRandomElements_ZeroSize(t *testing.T) {
	data := generateRandomElements(0)

	if len(data) != 0 {
		t.Errorf("Expected empty slice for size 0, got length %d", len(data))
	}
}

func TestMaximum_NormalCase(t *testing.T) {
	data := []int{10, 5, 20, 8, 15}
	if maximum(data) != 20 {
		t.Error("Failed Normal Case")
	}
}

func TestMaximum_EmptySlice(t *testing.T) {
	data := []int{}
	if maximum(data) != math.MinInt {
		t.Errorf("Expected %d, got %d", math.MinInt, maximum(data))
	}
}

func TestMaximum_AllNegative(t *testing.T) {
	data := []int{-5, -10, -3, -8}
	if maximum(data) != -3 {
		t.Error("Failed All Negative Case")
	}
}

func TestMaxChunks_Consistency(t *testing.T) {
	data := generateRandomElements(1000)
	if maximum(data) != maxChunks(data) {
		t.Error("Sequential and Parallel results differ")
	}
}
