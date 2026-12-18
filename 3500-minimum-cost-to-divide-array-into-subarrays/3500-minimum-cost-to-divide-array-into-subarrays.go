func minimumCost(nums []int, cost []int, _k int) int64 {
    n := len(nums)
    k := int64(_k)
    dp := make([]int64, n)
    pref := make([]int64, n)
    prefc := make([]int64, n)
    for i := 0; i < n; i++ {
        if i-1 >= 0 {
            pref[i] = pref[i-1]
            prefc[i] = prefc[i-1]
        }
        pref[i] += int64(nums[i])
        prefc[i] += int64(cost[i])
    }
    sm := func(l, r int) int64 {
        ret := prefc[r]
        if l-1 >= 0 { ret -= prefc[l-1] }
        return ret
    }
    for i := n-1; i >= 0; i-- {
        dp[i] = (pref[n-1] + k) * sm(i, n-1)
        for j := i+1; j < n; j++ {
            dp[i] = min(dp[i], (pref[j-1] + k) * sm(i, j-1) + dp[j] + k*sm(j, n-1))
        }
    }
    return dp[0]
}