package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{0, 1, 2, 10, 100, 100_000, 100_000_000}

	var elements []int
	for _, size := range sizes {
		elements = generateRandomElements(size)
		assert.Len(t, elements, size)
	}
}

func TestMaximum(t *testing.T) {
	data := [][]int{
		{},
		{1},
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		{4851159975549290933, 5030096008370352870, 6638149924405386314, 2188178415005124665, 3969536008007541168, 9092995908652929988, 6808247171810090961, 4256799496987548523},
	}
	maxData := []int{0, 1, 10, 9092995908652929988}

	for i, elements := range data {
		max := maximum(elements)
		assert.Equal(t, max, maxData[i])
	}
}
