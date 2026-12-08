func minimumAverageDifference(nums []int) int {
    n := len(nums)
    suff := make([]int64, n+1)
    for i := n-1; i >= 0; i-- {
        suff[i] = suff[i+1] + int64(nums[i])
    }
    inf := int64(1e18)
    mn := inf
    ans := 0
    tmp := int64(0)
    abs := func(x int64) int64 {
        if x < 0 { return -x }
        return x
    }
    for i, l, r := 0, int64(0), int64(0); i < n; i++ {
        l = (suff[0] - suff[i+1])/int64(i+1)
        if i == n-1 { r = 0 } else { r = (suff[i+1])/int64(n-1-i) }
        tmp = abs(r-l)
        if tmp < mn {
            mn = tmp
            ans = i
        }
    }
    return ans
}