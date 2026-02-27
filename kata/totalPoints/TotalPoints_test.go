package TotalPoints

import "testing"

func TestTotalPoints(t *testing.T) {
	inputs := make([][]string, 5);
	inputs[0] = []string{"1:0","2:0","3:0","4:0","2:1","3:1","4:1","3:2","4:2","4:3"}
	inputs[1] = []string{"1:1","2:2","3:3","4:4","2:2","3:3","4:4","3:3","4:4","4:4"}
	inputs[2] = []string{"0:1","0:2","0:3","0:4","1:2","1:3","1:4","2:3","2:4","3:4"}
	inputs[3] = []string{"1:0","2:0","3:0","4:0","2:1","1:3","1:4","2:3","2:4","3:4"}
	inputs[4] = []string{"1:0","2:0","3:0","4:4","2:2","3:3","1:4","2:3","2:4","3:4"}

	outputs := []int{30, 10, 0, 15, 12}

	for i, input := range inputs {
		expected := outputs[i]
		actual := TotalPoints(input)
		if (expected != actual) {
			t.Errorf("Error: expected %v but received %v", expected, actual)
		}


	}
	
}
