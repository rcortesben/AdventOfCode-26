package main

import (
	"bufio"
	"bytes"
	"os"
)

const (
	puzzleName = "puzzle.txt"
	colorsLen  = 6
)

var generalCount int = 0
var lines []string

func readAndParseFile() {
	f, err := os.Open(puzzleName)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}

func countInstructions(line string) int {
	var chars []byte
	count := 0
	for i := 0; i < len(line); i++ {
		if line[i] != '?' {
			if bytes.IndexByte(chars, line[i]) == -1 {
				chars = append(chars, line[i])
				count++
			}
		}
	}
	return count
}

func getNumOfRows(len, instruments int) int {
	numOfRows := len / instruments
	if len%instruments != 0 {
		numOfRows++
	}
	return numOfRows
}

func algorithm() int {
	count := 0
	counted := false
	for i := 0; i < len(lines); i++ {
		instructionsAmount := countInstructions(lines[i])
		if instructionsAmount == 0 || instructionsAmount == 1 {
			println("Counted:", lines[i])
			count += 1
			generalCount++
		} else {
			if i > 0 && counted == false {
				println("Not counted:", lines[i-1], countInstructions(lines[i-1]))
			}
			counted = false
			var isInvalid bool = false
			lineLen := len(lines[i])
			for instructionsAmount <= lineLen {
				rows := getNumOfRows(lineLen, instructionsAmount)
				//println("rows:", rows)
				//recorre la fila
				isInvalid = false
				for j := 0; j < instructionsAmount; j++ {
					var columnColor byte = '?'
					if isInvalid {
						break
					}
					//recorre la columna
					for l := 0; l < rows; l++ {
						if j+(l*instructionsAmount) >= lineLen || isInvalid {
							break
						}
						//println(string(columnColor), string(lines[i][j+(l*instructionsAmount)]))
						if columnColor == '?' && lines[i][j+(l*instructionsAmount)] != '?' {
							columnColor = lines[i][j+(l*instructionsAmount)]
						} else if columnColor != '?' && lines[i][j+(l*instructionsAmount)] != '?' {
							isInvalid = columnColor != lines[i][j+(l*instructionsAmount)]
						}
					}
				}
				if !isInvalid {
					//println("Instructions:", instructionsAmount, lines[i])
					println("Counted:", lines[i])
					count += instructionsAmount
					generalCount++
					counted = true
					break
				}
				instructionsAmount++
			}
		}

	}
	return count
}

func main() {
	readAndParseFile()
	count := algorithm()
	println(count)
	println(generalCount, len(lines))
}
