func getMaximumConsecutive(coins []int) int {
    slices.Sort(coins)
    ans := 0
    for _, i := range coins {
        if i > ans+1 { break }
        ans += i
    }
    return ans+1
}