package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	//have a position counter and a step tracker
	//read input from file we are interrested in the value of each character
	data, err := os.ReadFile("files/input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	//read input from file
	programmCommands := []string{}
	for _, char := range data {
		fmt.Printf("%c\n", char)
		programmCommands = append(programmCommands, string(char))
	}
	stepAmount, err := executeStandardProgram(programmCommands)
	if err != nil {
		fmt.Println("Error executing program:", err)
		return
	}

	fmt.Printf("Standard Program Steps: %d\n", stepAmount)

	extendedStepAmount, err := executeExtendedProgram(programmCommands)
	if err != nil {
		fmt.Println("Error executing extended program:", err)
		return
	}
	fmt.Printf("Extended Program Steps: %d\n", extendedStepAmount)

}

const colors = "roygbv"

func executeStandardProgram(commands []string) (int, error) {
	position := 0
	processingSteps := 0

	for _, command := range commands {
		target := strings.Index(colors, command)
		if len(command) != 1 || target < 0 {
			return 0, fmt.Errorf("invalid color: %q", command)
		}

		steps, newPosition := stepsTo(position, target)
		position = newPosition
		processingSteps += steps
	}

	return processingSteps, nil
}
func executeExtendedProgram(commands []string) (int, error) {
	const colors = "roygbv"

	position := 0 // red
	processingSteps := 0

	counts := make(map[string]int)
	for _, command := range commands {
		if len(command) != 1 {
			return 0, fmt.Errorf("invalid command %q", command)
		}

		valid := false
		for i := range colors {
			if command[0] == colors[i] {
				valid = true
				break
			}
		}
		if !valid {
			return 0, fmt.Errorf("invalid command %q", command)
		}

		counts[command]++
	}

	for range commands {
		// Try distances from longest to shortest.
		for steps := len(colors); steps >= 1; steps-- {
			nextPosition := (position + steps) % len(colors)
			nextColor := string(colors[nextPosition])

			if counts[nextColor] == 0 {
				continue
			}

			counts[nextColor]--
			processingSteps += steps
			position = nextPosition
			break
		}
	}

	return processingSteps, nil
}

func stepsTo(current, target int) (int, int) {
	steps := target - current
	if steps <= 0 {
		steps += len(colors)
	}
	return steps, target
}
