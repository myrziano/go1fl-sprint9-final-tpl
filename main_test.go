package main

import (
	"reflect"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{name: "ноль", size: 0, want: 0},
		{name: "отрицательный размер", size: -5, want: 0},
		{name: "один элемент", size: 1, want: 1},
		{name: "обычный размер", size: 1000, want: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("длина слайса = %d, ожидается %d", len(got), tt.want)
				return
			}
			for _, value := range got {
				if value <= 0 {
					t.Errorf("значение %d не является положительным числом", value)
					return
				}
			}
		})
	}
}

func TestGenerateRandomElementsRandom(t *testing.T) {
	first := generateRandomElements(100)
	second := generateRandomElements(100)
	if reflect.DeepEqual(first, second) {
		t.Error("два вызова генерации вернули одинаковые слайсы")
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "nil слайс", data: nil, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "максимум в начале", data: []int{100, 3, 7}, want: 100},
		{name: "максимум в середине", data: []int{3, 100, 7}, want: 100},
		{name: "максимум в конце", data: []int{3, 7, 100}, want: 100},
		{name: "одинаковые элементы", data: []int{5, 5, 5}, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидается %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
	}{
		{name: "пустой слайс", data: []int{}},
		{name: "nil слайс", data: nil},
		{name: "один элемент", data: []int{42}},
		{name: "меньше восьми элементов", data: []int{3, 17, 8, 5, 20}},
		{name: "ровно восемь элементов", data: []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{name: "размер не делится на восемь", data: []int{9, 4, 25, 14, 1, 88, 3, 7, 61, 12}},
		{name: "максимум в хвосте слайса", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 100, 9}},
		{name: "большой слайс", data: generateRandomElements(10000)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			want := maximum(tt.data)
			if got != want {
				t.Errorf("maxChunks вернул %d, ожидается %d", got, want)
			}
		})
	}
}
