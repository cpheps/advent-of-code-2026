package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

const (
	p1InputFileName = "p1_input.txt"
)

func main() {
	inputs, err := readInput(p1InputFileName)
	if err != nil {
		log.Fatal("failed to read input", err)
	}

	pairs := formatInputs(inputs)

	if len(pairs) < 3 {
		log.Fatal("not enough inputs")
	}

	mostCommonResult := getMostCommon(pairs)
	log.Println("most common result:", mostCommonResult)

	leastCommonResult := getLeastCommon(pairs)
	log.Println("least common result:", leastCommonResult)
}

func readInput(inputFileName string) (map[int]int, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("readfile: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	inputs := make(map[int]int)
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("string convert: %w", err)
		}

		val := inputs[num]
		inputs[num] = val + 1
	}

	return inputs, nil
}

type inputPair struct {
	Val   int
	Count int
}

func formatInputs(inputs map[int]int) []inputPair {
	pairs := make([]inputPair, 0, len(inputs))
	for input, count := range inputs {
		pairs = append(pairs, inputPair{
			Val:   input,
			Count: count,
		})
	}

	slices.SortFunc(pairs, func(a inputPair, b inputPair) int {
		return b.Count - a.Count
	})

	return pairs
}

func getMostCommon(pairs []inputPair) int {
	return pairs[0].Val * pairs[1].Val * pairs[2].Val
}

func getLeastCommon(pairs []inputPair) int {
	numInputs := len(pairs)
	return pairs[numInputs-1].Val * pairs[numInputs-2].Val * pairs[numInputs-3].Val
}
