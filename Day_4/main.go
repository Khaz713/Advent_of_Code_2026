package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	input, err := os.Open("Day_4/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var barcodes [][]rune
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		barcodes = append(barcodes, []rune(scanner.Text()))
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
	}
	err = input.Close()
	if err != nil {
		log.Fatal(err)
	}
	totalInstructions := 0

	for _, barcode := range barcodes {
		totalInstructions += findPattern(barcode)
	}
	fmt.Println(totalInstructions)

	combinedBarcode := make([]rune, 0)
	for _, barcode := range barcodes {
		combinedBarcode = append(combinedBarcode, barcode...)
	}
	fmt.Println(findPattern(combinedBarcode))
}

func findPattern(barcode []rune) int {
	n := len(barcode)

	for l := 1; l <= n; l++ {
		valid := true
		for pos := 0; pos < l; pos++ {
			var resolved rune = '?'
			for idx := pos; idx < n; idx += l {
				char := barcode[idx]
				if char != '?' {
					if resolved == '?' {
						resolved = char
					} else if resolved != char {
						valid = false
						break
					}
				}
			}
			if !valid {
				break
			}
		}

		if valid {
			return l
		}
	}

	return n
}
