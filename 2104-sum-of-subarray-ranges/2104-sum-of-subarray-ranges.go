func subArrayRanges(nums []int) int64 {
    ans := int64(0)
    n := len(nums)
    for i := 0; i < n; i++ {
        for j, mn, mx := i, nums[i], nums[i]; j >= 0; j-- {
            mn = min(mn, nums[j])
            mx = max(mx, nums[j])
            ans += int64(mx-mn)
        }
    }
    return ans
}