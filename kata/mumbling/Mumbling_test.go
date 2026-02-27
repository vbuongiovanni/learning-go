package mumbling

import "testing"

func TestAccum(t *testing.T) {


    cases := [3]string{"abcd", "RqaEzty", "cwAt"}
    expected := [3]string{"A-Bb-Ccc-Dddd", "R-Qq-Aaa-Eeee-Zzzzz-Tttttt-Yyyyyyy", "C-Ww-Aaa-Tttt"}

    for i,v := range cases {
        expected := expected[i];
        actual := Accum(v)
        if (actual != expected) {
            t.Errorf("Fail: Expected: %v but received %v", expected, actual )
        }
    }

}
