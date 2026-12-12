func maxProduct(nums []int) int64 {
    mx, mn := int64(0), int64(0)
    ans := int64(0)
    abs := func(x int64) int64 {
        if x < 0 { return -x }
        return x
    }
    for _, i := range nums {
        ans = max(ans, abs(mx * int64(i)), abs(mn * int64(i)))
        mx = max(mx, int64(i))
        mn = min(mn, int64(i))
    }
    return ans * 100000
}