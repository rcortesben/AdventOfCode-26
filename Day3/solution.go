package main

import (
	"bufio"
	"os"
)

const (
	puzzleName = "puzzle.txt"
)

type GridData struct {
	cols, rows int
	grid       [][]byte
}

func readAndParseFile(gridData *GridData) {

	f, err := os.Open(puzzleName)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		gridData.grid = append(gridData.grid, []byte(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	gridData.rows = len(gridData.grid)
	gridData.cols = len(gridData.grid[0])
}

var count = 0
var bonusCount = 0

func auxAlgorithm(gridData *GridData, highY, lowY, x int) {
	dist := x + (lowY - highY)
	if dist < gridData.cols &&
		gridData.grid[highY][dist] == '#' &&
		gridData.grid[lowY][dist] == '#' {
		count++
	}
}

func algorithm(gridData *GridData) {
	row := 0
	col := 0

	for row < gridData.rows-1 {
		col = 0
		for col < gridData.cols-1 {
			if gridData.grid[row][col] == '#' {
				auxY := row + 1
				for auxY < gridData.rows {
					if gridData.grid[auxY][col] == '#' {
						auxAlgorithm(gridData, row, auxY, col)
					}
					auxY++
				}
			}
			col++
		}
		row++
	}

}

func isOnLimits(x, y, highX, highY int) bool {
	if x >= highX || y >= highY || x < 0 || y < 0 {
		return false
	}
	return true
}

func auxBonusAlgorithm(gridData *GridData, x, y, rightCorner int) {
	rowLimit := gridData.rows
	colLimit := gridData.cols
	row := 0
	for row < rowLimit-1 {
		col := rightCorner
		for col < colLimit {
			if gridData.grid[row][col] == '#' {
				if row > y {
					distY := row - y
					distX := col - x
					if isOnLimits(y+distX, x-distY, colLimit, rowLimit) && isOnLimits(row+distX, col-distY, colLimit, rowLimit) &&
						gridData.grid[y+distX][x-distY] == '#' && gridData.grid[row+distX][col-distY] == '#' {
						bonusCount++
					}

				} else if row == y {
					dist := col - x
					if y+dist < rowLimit && row+dist < rowLimit && gridData.grid[y+dist][x] == '#' && gridData.grid[row+dist][col] == '#' {
						bonusCount++
					}
				}
			}
			col++
		}
		row++
	}
}

func bonusAlgorithm(gridData *GridData) {
	row := 0
	col := 0

	for row < gridData.rows-1 {
		col = 0
		for col < gridData.cols-1 {
			if gridData.grid[row][col] == '#' {
				auxBonusAlgorithm(gridData, col, row, col+1)
			}
			col++
		}
		row++
	}

}

func main() {
	var gridData GridData

	readAndParseFile(&gridData)

	println(gridData.cols, gridData.rows, string(gridData.grid[0]))
	algorithm(&gridData)
	println(count)
	bonusAlgorithm(&gridData)
	println(bonusCount)
}
