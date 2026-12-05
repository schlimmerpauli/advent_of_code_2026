package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	parsedFile, err := readInput("files/input.txt")
	if err != nil {
		panic(err)
	}

	mapCounts := make(map[string]int)

	for _, line := range parsedFile {
		mapCounts[line]++
	}
	topThreeKeys := getTopThreeKeys(mapCounts)
	a, _ := strconv.Atoi(topThreeKeys[0])
	b, _ := strconv.Atoi(topThreeKeys[1])
	c, _ := strconv.Atoi(topThreeKeys[2])
	fmt.Println("topThreeKeys Multiplyed:", a*b*c)

	lowestThreeKeys := getLowestThreeKeys(mapCounts)
	x, _ := strconv.Atoi(lowestThreeKeys[0])
	y, _ := strconv.Atoi(lowestThreeKeys[1])
	z, _ := strconv.Atoi(lowestThreeKeys[2])
	fmt.Println("lowestThreeKeys Multiplyed:", x*y*z)

}

func getLowestThreeKeys(mapCounts map[string]int) [3]string {
	lowestKeys := [3]string{}
	lowestCounts := [3]int{math.MaxInt, math.MaxInt, math.MaxInt}

	for key, count := range mapCounts {
		if count < lowestCounts[0] {
			lowestCounts[0] = count
			lowestKeys[0] = key
			if lowestCounts[0] < lowestCounts[1] {
				lowestCounts[0], lowestCounts[1] = lowestCounts[1], lowestCounts[0]
				lowestKeys[0], lowestKeys[1] = lowestKeys[1], lowestKeys[0]
			}
			if lowestCounts[1] < lowestCounts[2] {
				lowestCounts[1], lowestCounts[2] = lowestCounts[2], lowestCounts[1]
				lowestKeys[1], lowestKeys[2] = lowestKeys[2], lowestKeys[1]
			}
		}
	}
	return lowestKeys
}

func readInput(s string) ([]string, error) {
	data, err := os.ReadFile(s)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), err
}

func getTopThreeKeys(mapCounts map[string]int) []string {
	topKeys := make([]string, 3)
	topCounts := []int{0, 0, 0}
	for key, count := range mapCounts {
		if count > topCounts[0] {
			topCounts[0] = count
			topKeys[0] = key
			if topCounts[0] > topCounts[1] {
				topCounts[0], topCounts[1] = topCounts[1], topCounts[0]
				topKeys[0], topKeys[1] = topKeys[1], topKeys[0]
			}
			if topCounts[1] > topCounts[2] {
				topCounts[1], topCounts[2] = topCounts[2], topCounts[1]
				topKeys[1], topKeys[2] = topKeys[2], topKeys[1]
			}
		}
	}
	return topKeys
}
