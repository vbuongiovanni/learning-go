package catyearsdogyears

import "testing"

func TestCalculateYears(t *testing.T) {
	tests := []struct{
		name     string
		input    int
		expected [3]int
	}{
		{"Test 1",  1, [3]int{1, 15, 15}},
		{"Test 2",  2, [3]int{2, 24, 24}},
		{"Test 3", 10, [3]int{10, 56, 64}},
	}

	for _, test := range tests {
		actual := CalculateYears(test.input)
		expected := test.expected
		if (actual != expected) {
			t.Errorf("FAIL: %v - Expected %v but received %v", test.name, expected, actual)

		}
	}
	
}