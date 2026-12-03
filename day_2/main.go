package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

const (
	inputFileName = "input.txt"
	baseStep      = 'r'
)

func main() {
	path, err := readInput(inputFileName)
	if err != nil {
		log.Fatalln("failed to read input:", err)
	}

	firstDistance := calculatePathDistance(path)
	log.Println("First Distance:", firstDistance)

	longestPath := constructLongestPath(path)
	longestDistance := calculatePathDistance(longestPath)
	log.Println("Longest Distance:", longestDistance)
}

func readInput(inputFileName string) ([]rune, error) {
	data, err := os.ReadFile(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	// trim whitespace
	cleanString := strings.TrimSpace(string(data))
	return []rune(cleanString), nil
}

func calculatePathDistance(path []rune) int {
	currentSpot, distance := baseStep, 0
	for _, nextSpot := range path {
		distance += getTraversalDistance(currentSpot, nextSpot)
		currentSpot = nextSpot
	}
	return distance
}

var pattern = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
var patternLen = 6

func getTraversalDistance(currentSpot, targetSpot rune) int {
	if currentSpot == targetSpot {
		return 6
	}

	currentIndex := slices.Index(pattern, currentSpot)
	targetIndex := slices.Index(pattern, targetSpot)

	if currentIndex == -1 || targetIndex == -1 {
		return 0
	}

	distance := (targetIndex - currentIndex)
	if distance < 0 {
		distance += patternLen
	}
	return distance
}

func constructLongestPath(basePath []rune) []rune {
	// Construct a count of each color in the path
	colorCount := make(map[rune]int, 6)
	for _, color := range basePath {
		colorCount[color]++
	}

	longestPath := make([]rune, len(basePath))
	currentColor := baseStep
	stepCount := colorCount[currentColor]

	for i := 0; i < len(longestPath); {
		for range stepCount {
			longestPath[i] = currentColor
			i++
			delete(colorCount, currentColor)
		}

		// Find next color
		currentIndex := slices.Index(pattern, currentColor)
		for j := 5; j > 0; j-- {
			nextIndex := (currentIndex + j) % patternLen
			nextColor := pattern[nextIndex]
			if count, ok := colorCount[nextColor]; ok {
				currentColor = nextColor
				stepCount = count
				break
			}
		}
	}

	return longestPath
}
