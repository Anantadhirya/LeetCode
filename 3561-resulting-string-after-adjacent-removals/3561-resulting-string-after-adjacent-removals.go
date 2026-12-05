func resultingString(s string) string {
    n := len(s)
    ans := make([]rune, n)
    len := 0
    for _, i := range s {
        if len != 0 && ((ans[len-1] - i + 26) % 26 == 1 || (ans[len-1] - i + 26) % 26 == 25) {
            len--
            continue
        }
        len++
        ans[len-1] = i
    }
    return string(ans[:len])
}