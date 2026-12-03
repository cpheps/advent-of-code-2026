package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"slices"
)

const (
	inputFileName = "input.txt"
)

func main() {
	path, err := readInput(inputFileName)
	if err != nil {
		log.Fatalln("failed to read input:", err)
	}

	currentSpot, distance := 'r', 0
	for _, nextSpot := range path {
		distance += getTraversalDistance(currentSpot, nextSpot)
		currentSpot = nextSpot
	}

	log.Println("Distance:", distance)
}

func readInput(inputFileName string) ([]rune, error) {
	data, err := os.ReadFile(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	return bytes.Runes(data), nil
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
