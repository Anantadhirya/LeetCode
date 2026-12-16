func longestSubarray(nums []int) int {
    n := len(nums)
    dp1 := make([]int, n)
    dp2 := make([]int, n)
    for i := 0; i < n; i++ {
        dp1[i] = 1
        if i-1 >= 0 && nums[i-1] <= nums[i] {
            dp1[i] += dp1[i-1]
        }
    }
    for i := n-1; i >= 0; i-- {
        dp2[i] = 1
        if i+1 < n && nums[i] <= nums[i+1] {
            dp2[i] += dp2[i+1]
        }
    }
    ans := 1
    for i := 0; i < n; i++ {
        if i-1 >= 0 { ans = max(ans, dp1[i-1] + 1) }
        if i+1 < n { ans = max(ans, dp2[i+1] + 1) }
        if i-1 >= 0 && i+1 < n && nums[i-1] <= nums[i+1] { ans = max(ans, dp1[i-1] + dp2[i+1] + 1) }
    }
    return ans
}