func secondHighest(s string) int {
    cnt := make([]int, 10)
    for _, c := range s {
        if '0' <= c && c <= '9' { cnt[int(c-'0')]++ }
    }
    x := 0
    for i := 9; i >= 0; i-- {
        if cnt[i] == 0 { continue }
        x++
        if x == 2 { return i }
    }
    return -1
}