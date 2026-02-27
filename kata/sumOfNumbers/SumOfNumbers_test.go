package sumofnumbers

import (
	"testing"
)

func TestSumOfNumbers(t *testing.T) {

    from := [16]int{0, 1, 5, 505, 321, 0, -50, -1, -5, -505, -321, 0, -5, 5, -17, 17}
    to := [16]int{1, 2, -1, 4, 123, -1, 0, -5, -5, 4, 123, 0, -1, 1, -17, 17}
    expected := [16]int{1,3,14,127759,44178,-1,-1275,-15,-5,-127755,-44055,0,-15,15,-17,17}

    // res := SumOfNumbers(505, 4)
    // fmt.Println(res)
    for i, f := range from {
        v := SumOfNumbers(f, to[i])
        e := expected[i]

        if (v != e) {
            t.Errorf("fail with SumOfNumbers(%v, %v) expected: %v but received %v\n", f, to[i], e, v)
        }
    }
}
