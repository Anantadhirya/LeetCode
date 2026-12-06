func complexNumberMultiply(num1 string, num2 string) string {
    f := func(s string) [2]int {
        ret := strings.Split(s, "+")
        a, _ := strconv.Atoi(ret[0])
        b, _ := strconv.Atoi(ret[1][:len(ret[1])-1])
        return [2]int{a, b}
    }
    a := f(num1)
    b := f(num2)
    ret := [2]int{a[0]*b[0] - a[1]*b[1], a[0]*b[1] + a[1]*b[0]}
    return strconv.Itoa(ret[0]) + "+" + strconv.Itoa(ret[1]) + "i"
}