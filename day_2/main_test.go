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
