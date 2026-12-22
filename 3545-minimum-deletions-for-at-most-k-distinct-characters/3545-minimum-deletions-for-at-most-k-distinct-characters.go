func minDeletion(s string, k int) int {
    cnt := make([]int, 26)
    for _, c := range s {
        cnt[int(c-'a')]++
    }
    slices.Sort(cnt)
    ans := 0
    for i := 26-1-k; i >= 0; i-- {
        ans += cnt[i]
    }
    return ans
}