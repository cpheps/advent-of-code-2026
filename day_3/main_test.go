package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_processForrest(t *testing.T) {
	testCases := []struct {
		name     string
		input    [][]byte
		expected int
	}{
		{
			name: "One",
			input: [][]byte{
				{'#', '.', '.', '.', '#'},
				{'.', '.', '.', '.', '.'},
				{'.', '.', '.', '.', '.'},
				{'.', '.', '.', '.', '.'},
				{'#', '.', '.', '.', '#'},
			},
			expected: 1,
		},
		{
			name: "Two",
			input: [][]byte{
				{'.', '#', '#', '.', '.'},
				{'.', '#', '#', '.', '#'},
				{'.', '.', '.', '.', '.'},
				{'#', '.', '#', '#', '.'},
				{'.', '.', '#', '#', '.'},
			},
			expected: 2,
		},
		{
			name: "Five",
			input: [][]byte{
				{'#', '.', '#', '.', '#'},
				{'.', '.', '.', '.', '.'},
				{'#', '.', '#', '.', '#'},
				{'.', '.', '.', '.', '.'},
				{'#', '.', '#', '.', '#'},
			},
			expected: 5,
		},
		{
			name: "Thirty",
			input: [][]byte{
				{'#', '#', '#', '#', '#'},
				{'#', '#', '#', '#', '#'},
				{'#', '#', '#', '#', '#'},
				{'#', '#', '#', '#', '#'},
				{'#', '#', '#', '#', '#'},
			},
			expected: 30,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := processForrest(tc.input)
			require.Equal(t, tc.expected, actual)
		})
	}
}
