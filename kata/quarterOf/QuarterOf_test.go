package katas

import "testing"

func TestCreatePhoneNumber(t *testing.T) {
    months := [12]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}

    for _, m := range months {
        actual := QuarterOf(m)
        isEqual := false
        if (m <= 3) {
            isEqual = actual == 1
        } else if (m <= 6) {
            isEqual = actual == 2
        } else if (m <= 9) {
            isEqual = actual == 3
        } else {
            isEqual = actual == 4
        }
        if (!isEqual) {
            t.Errorf("nope")
        }
    }

}
