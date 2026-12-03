package main

import "os"

const (
	puzzleName  = "puzzle.txt"
	totalColors = 6
)

var colorsAmount = map[string]int{
	"r": 0,
	"o": 0,
	"y": 0,
	"g": 0,
	"b": 0,
	"v": 0,
}

var colors = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func readFile() string {
	b, err := os.ReadFile(puzzleName)
	if err != nil {
		panic(err)
	}

	return string(b)
}

func doTravel(content string) int {
	counter := 0
	currentColor := "r"
	for _, strC := range content {
		c := string(strC)
		if colors[currentColor] < colors[c] {
			counter += (colors[c] - colors[currentColor])
			currentColor = c
		} else if colors[currentColor] > colors[c] {
			counter += (totalColors - colors[currentColor] + colors[c])
			currentColor = c
		} else {
			counter += 6
		}
	}
	return counter
}

func countColors(content string) {
	for _, strC := range content {
		c := string(strC)
		colorsAmount[c]++
	}
}

func getTotalDistance() int {
	distanceToChangeColor := 5
	totalDistance := 0
	for k, v := range colorsAmount {
		if k == "r" {
			totalDistance += (v * 6)
		} else {
			totalDistance += (((v - 1) * 6) + distanceToChangeColor)
		}
	}
	return totalDistance
}

func main() {
	content := readFile()

	println(doTravel(content))

	countColors(content)
	println(getTotalDistance())
}
