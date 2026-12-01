package main

import (
	"bufio"
	"os"
	"strconv"
)

const (
	challengeFile   string = "puzzle1.txt"
	numOfChallenges        = 2
	numOfThings            = 6
	maxProductId           = 999

	firstHighIndex  = 0
	secondHighIndex = 1
	thirdHighIndex  = 2
	firstLowIndex   = 3
	secondLowIndex  = 4
	thirdLowIndex   = 5
)

type Pair struct {
	id    int
	count int
}

var things = map[int]int{}

func readAndParseFile(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	fileScanner := bufio.NewScanner(f)

	for fileScanner.Scan() {
		line := fileScanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		things[id]++
	}

	if err := fileScanner.Err(); err != nil {
		panic(err)
	}
}

func movePairValues(customer *Pair, provider *Pair) {
	customer.id = provider.id
	customer.count = provider.count
}

func lookForEdges() [numOfThings]Pair {
	var pairs [numOfThings]Pair

	pairs[firstLowIndex].count = maxProductId

	for id, count := range things {
		if count > pairs[firstHighIndex].count {
			movePairValues(&pairs[thirdHighIndex], &pairs[secondHighIndex])
			movePairValues(&pairs[secondHighIndex], &pairs[firstHighIndex])
			movePairValues(&pairs[firstHighIndex], &Pair{id, count})
		} else {
			if count > pairs[secondHighIndex].count {
				movePairValues(&pairs[thirdHighIndex], &pairs[secondHighIndex])
				movePairValues(&pairs[secondHighIndex], &Pair{id, count})
			} else {
				if count > pairs[thirdHighIndex].count {
					movePairValues(&pairs[thirdHighIndex], &Pair{id, count})
				}
			}
		}

		if count < pairs[firstLowIndex].count {
			movePairValues(&pairs[thirdLowIndex], &pairs[secondLowIndex])
			movePairValues(&pairs[secondLowIndex], &pairs[firstLowIndex])
			movePairValues(&pairs[firstLowIndex], &Pair{id, count})
		} else {
			if count < pairs[secondLowIndex].count {
				movePairValues(&pairs[thirdLowIndex], &pairs[secondLowIndex])
				movePairValues(&pairs[secondLowIndex], &Pair{id, count})
			} else {
				if count < pairs[thirdLowIndex].count {
					movePairValues(&pairs[thirdLowIndex], &Pair{id, count})
				}
			}
		}
	}

	return pairs
}

func main() {
	readAndParseFile(challengeFile)

	pairs := lookForEdges()

	i := 0
	total := 1
	println("Part 1")
	for i < numOfThings/numOfChallenges {
		total *= pairs[i].id
		println("id:", pairs[i].id, "count:", pairs[i].count)
		i++
	}
	println("Total:", total)

	println("----------------")

	total = 1
	println("Part 2")
	for i < numOfThings {
		total *= pairs[i].id
		println("id:", pairs[i].id, "count:", pairs[i].count)
		i++
	}
	println("Total:", total)
}
