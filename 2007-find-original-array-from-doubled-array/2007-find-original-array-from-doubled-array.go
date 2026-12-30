func findOriginalArray(changed []int) []int {
    n := len(changed)
    if n % 2 == 1 { return []int{} }
    ans := make([]int, 0, n/2)
    m := make(map[int]int, n)
    for _, i := range changed { m[i]++ }
    for _, i := range slices.Sorted(maps.Keys(m)) {
        for m[i] > 0 {
            ans = append(ans, i)
            m[i]--
            m[2*i]--
            if m[2*i] < 0 { return []int{} }
        }
    }
    return ans
}