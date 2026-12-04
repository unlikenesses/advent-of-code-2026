package main

import (
	"fmt"

	"github.com/unlikenesses/utils"
)

func main() {
	lines := utils.ReadInput()
	waypointString := "roygbv"
	waypoints := make(map[rune]int)
	for i, c := range waypointString {
		waypoints[c] = i
	}

	partOne(lines[0], waypoints)
	partTwo(lines[0], waypointString, waypoints)
}

func partOne(commands string, waypoints map[rune]int) {
	distance := 0
	position := 0

	for _, c := range commands {
		waypointPos := waypoints[c]
		distanceMoved := 0
		if waypointPos > position {
			distanceMoved = waypointPos - position
		} else if waypointPos < position {
			distanceMoved = (len(waypoints) - position) + waypointPos
		} else if waypointPos == position {
			distanceMoved += len(waypoints)
		}
		distance += distanceMoved
		position = waypointPos
	}

	fmt.Println(distance)
}

func partTwo(commands string, waypointString string, waypoints map[rune]int) {
	commandsMap := makeCommandsMap(commands)
	distance := 0
	current := commands[0]
	for {
		distanceMap := getDistanceMap(rune(current), waypointString, waypoints)
		for i := len(waypoints); i > 0; i-- {
			if commandsMap[distanceMap[i]] > 0 {
				distance += i
				commandsMap[distanceMap[i]]--
				current = byte(distanceMap[i])
				break
			}
		}
		if exhausted(commandsMap) {
			break
		}
	}
	fmt.Println(distance)
}

func exhausted(commandsMap map[rune]int) bool {
	for _, v := range commandsMap {
		if v > 0 {
			return false
		}
	}
	return true
}

func makeCommandsMap(commands string) map[rune]int {
	commandsMap := make(map[rune]int)
	for _, c := range commands {
		commandsMap[c] += 1
	}

	return commandsMap
}

func getDistanceMap(current rune, waypointString string, waypoints map[rune]int) map[int]rune {
	pos := waypoints[current]

	distanceMap := make(map[int]rune)
	distance := len(waypoints)
	for i := 0; i < len(waypoints); i++ {
		distanceMap[distance] = rune(waypointString[pos])
		pos--
		if pos < 0 {
			pos = len(waypoints) - 1
		}
		distance--
	}

	return distanceMap
}
