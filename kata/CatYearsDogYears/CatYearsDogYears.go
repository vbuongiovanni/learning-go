package catyearsdogyears

// I have a cat and a dog.

// I got them at the same time as kitten/puppy. That was humanYears years ago.

// Return their respective ages now as [humanYears,catYears,dogYears]

// NOTES:

// humanYears >= 1
// humanYears are whole numbers only
// Cat Years
// 15 cat years for first year
// +9 cat years for second year
// +4 cat years for each year after that
// Dog Years
// 15 dog years for first year
// +9 dog years for second year
// +5 dog years for each year after that

func CalculateYears(years int) [3]int {

	if years < 1 {
		return [3]int{}
	}

	if years == 1 {
		return [3]int{years, 15, 15}
	}
	
	cat, dog := 24, 24
	if years > 2 {
		diff := years - 2
		cat += diff * 4
		dog += diff * 5

	}

	return [3]int{years, cat, dog}
}