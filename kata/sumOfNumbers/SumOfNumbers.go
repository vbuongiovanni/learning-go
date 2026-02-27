package sumofnumbers

func SumOfNumbers(a, b int) int {
    if a > b {
      a, b = b, a
    }

    diff := b - a

    sum := a

    for i:= 0; i < diff; i++ {
        sum += (1 + a + i)
    }

    return sum
}
