package buildtower

// Build a pyramid-shaped tower, as an array/list of strings, given a positive integer number of floors. A tower block is represented with "*" character.

import (
	"strings"
)

func BuildTower (nFloors int) []string {
	floors := make([]string, nFloors)

	i := 0
	padWidth := nFloors * 2
	
	for i < nFloors {
		block := strings.Repeat("*", (i * 2) + 1)
		ws := (padWidth - len(block) - 1) / 2
		for j := 0 ; j < ws; j++ {
			block = " " + block + " "
		}
		floors[i] += block
		i += 1
	}

	return floors
}