func minOperations(s string) int {
    ans := 0
    for _, c := range s {
        ans = max(ans, int('z'-c+1)%26)
    }
    return ans
}