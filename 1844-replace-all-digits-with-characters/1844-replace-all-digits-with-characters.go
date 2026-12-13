func replaceDigits(s string) string {
    n := len(s)
    ans := make([]byte, n)
    for i := range s {
        if i % 2 == 0 {
            ans[i] = s[i]
        } else {
            ans[i] = s[i-1] + (s[i]-'0')
        }
    }
    return string(ans)
}