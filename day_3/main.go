package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
)

const (
	inputFileName = "input.txt"
	treeByte      = byte('#')
)

func main() {
	forrest, err := readInput(inputFileName)
	if err != nil {
		log.Fatalln("input error:", err)
	}

	count := processForrest(forrest)
	log.Println("Num trees:", count)
}

func readInput(inputFileName string) ([][]byte, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	forrest := make([][]byte, 0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row := make([]byte, 0)
		line := scanner.Bytes()
		line = bytes.TrimSpace(line)
		for _, byte := range line {
			row = append(row, byte)
		}
		forrest = append(forrest, row)
	}
	if scanner.Err() != nil {
		return nil, fmt.Errorf("scan error: %w", err)
	}

	return forrest, nil
}

func processForrest(forrest [][]byte) int {
	count := 0
	for i := range forrest {
		row := forrest[i]
		for j, val := range row {
			if val != treeByte {
				continue
			}

			for k := j + 1; k < len(row); k++ {
				if row[k] != treeByte {
					continue
				}

				bottomRow := k - j + i
				if bottomRow > len(forrest)-1 {
					continue
				}

				top := row[j : k+1]
				bottom := forrest[bottomRow][j : k+1]

				if isSquare(top, bottom) {
					count++
				}
			}
		}
	}
	return count
}

func isSquare(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	return a[0] == treeByte && b[0] == treeByte &&
		a[len(a)-1] == treeByte && b[len(b)-1] == treeByte
}
