func longestArithmetic(nums []int) int {
    n := len(nums)
    dp1 := make([]int, n)
    dp2 := make([]int, n)
    for i := 0; i < n; i++ {
        dp1[i] = 1
        if i-1 >= 0 { dp1[i] = 2 }
        if i-2 >= 0 && nums[i] - nums[i-1] == nums[i-1] - nums[i-2] { dp1[i] = dp1[i-1] + 1 }
    }
    for i := n-1; i >= 0; i-- {
        dp2[i] = 1
        if i+1 < n { dp2[i] = 2 }
        if i+2 < n && nums[i] - nums[i+1] == nums[i+1] - nums[i+2] { dp2[i] = dp2[i+1] + 1 }
    }
    ans := 1
    for i := 0; i < n; i++ {
        if i-1 >= 0 { ans = max(ans, dp1[i-1] + 1) }
        if i+1 < n { ans = max(ans, dp2[i+1] + 1) }
        if i-1 >= 0 && i+1 < n {
            diff := (nums[i+1]-nums[i-1])/2
            if nums[i-1] + 2*diff != nums[i+1] { continue }
            if i-2 >= 0 && diff == nums[i-1] - nums[i-2] { ans = max(ans, dp1[i-1] + 2) }
            if i+2 < n && diff == nums[i+2] - nums[i+1] { ans = max(ans, dp2[i+1] + 2) }
            if i-2 >= 0 && i+2 < n && diff == nums[i-1] - nums[i-2] && diff == nums[i+2] - nums[i+1] { ans = max(ans, dp1[i-1] + 1 + dp2[i+1]) }
        }
    }
    return ans
}