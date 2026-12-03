package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_getTraversalDistance(t *testing.T) {
	testCases := []struct {
		name        string
		currentSpot rune
		targetSpot  rune
		expected    int
	}{
		{
			name:        "Same letter",
			currentSpot: 'v',
			targetSpot:  'v',
			expected:    6,
		},
		{
			name:        "one step",
			currentSpot: 'r',
			targetSpot:  'o',
			expected:    1,
		},
		{
			name:        "three steps",
			currentSpot: 'o',
			targetSpot:  'b',
			expected:    3,
		},
		{
			name:        "wrap around",
			currentSpot: 'b',
			targetSpot:  'g',
			expected:    5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := getTraversalDistance(tc.currentSpot, tc.targetSpot)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func Test_constructLongestPath(t *testing.T) {
	testCases := []struct {
		name     string
		input    []rune
		expected []rune
	}{
		{
			name:     "One",
			input:    []rune("vrvbvg"),
			expected: []rune("rvvvbg"),
		},
		{
			name:     "Two",
			input:    []rune("groovyyoyo"),
			expected: []rune("rvgyyyoooo"),
		},
		{
			name:     "Three",
			input:    []rune("roygbvroygbvroygbv"),
			expected: []rune("rrrvvvbbbgggyyyooo"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := constructLongestPath(tc.input)
			require.Equal(t, tc.expected, actual)
		})
	}
}
