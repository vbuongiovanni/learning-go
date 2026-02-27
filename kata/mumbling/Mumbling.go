package mumbling

import (
	"strings"
)

func Accum(s string) string {

    split := strings.Split(s, "")

    v := ""

    for i, c := range split {
        newChars := strings.Split(strings.Repeat(c, i + 1), "")
        if (i > 0) {
            v += "-"
        }
        for j, nc := range newChars {
            if (j == 0) {
                v += strings.ToUpper(nc)
            } else {
                v += strings.ToLower(nc)
            }
        }
    }

    return v
}
