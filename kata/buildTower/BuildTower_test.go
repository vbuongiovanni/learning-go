package buildtower

import (
	"fmt"
	"testing"
)

func TestBuildTower(t *testing.T) {
	input := []int{1, 2, 3}
	output := [][]string{[]string{"*"}, []string{" * ", "***"}, []string{"  *  ", " *** ", "*****"}}
	for i, v := range input {
		actual := BuildTower(v)
		expected := output[i]

		for j, a := range actual {
			e := expected[j]
			if (e != a) {
				t.Errorf("Error! Expected: %v but received Actual: %v", e, a)
			} else {
				fmt.Printf("i: %v, j: %v, e: %v, a: %v\n", i, j, e, a)
			}
		}
	}
}