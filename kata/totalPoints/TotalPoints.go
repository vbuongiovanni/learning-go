package TotalPoints

import (
	"strconv"
	"strings"
)

func TotalPoints (games []string) int {
	v := 0

	for _, g := range games {
		scores := strings.Split(g, ":")
		// check length before destructure to prevent panics
		if len(scores) < 2 {
			continue
		}
		x, err := strconv.Atoi(scores[0])
		if err != nil {
			continue
		}
		y, err := strconv.Atoi(scores[1])
		if err != nil {
			continue
		}

		switch {
			case x == y:
				v += 1
			case x > y:
				v += 3
		}
	}

	return v
}