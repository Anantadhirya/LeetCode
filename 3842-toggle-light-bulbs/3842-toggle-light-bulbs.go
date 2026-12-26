func toggleLightBulbs(bulbs []int) []int {
    m := make(map[int]int, len(bulbs))
    ans := make([]int, 0, len(bulbs))
    for _, i := range bulbs { m[i]++ }
    for i, c := range m {
        if c % 2 == 1 { ans = append(ans, i) }
    }
    slices.Sort(ans)
    return ans
}