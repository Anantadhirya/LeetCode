func appealSum(s string) int64 {
    lst := make([]int, 26)
    for i := 0; i < 26; i++ { lst[i] = -1 }
    cnt := int64(0)
    ans := int64(0)
    for i := range s {
        c := int(s[i]-'a')
        cnt += int64(i - lst[c])
        lst[c] = i
        ans += cnt
    }
    return ans
}