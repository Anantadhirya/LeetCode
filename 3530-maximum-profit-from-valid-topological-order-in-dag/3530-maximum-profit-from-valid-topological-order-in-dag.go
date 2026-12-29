func maxProfit(n int, edges [][]int, score []int) int {
    req := make([]int, n)
    for _, i := range edges {
        req[i[1]] |= (1<<i[0])
    }
    memo := make([]int, (1<<n))
    vis := make([]bool, (1<<n))
    var dp func(mask int) int
    dp = func(mask int) int {
        if mask == 0 { return 0 }
        if vis[mask] { return memo[mask] }
        ret := -1
        cnt := bits.OnesCount(uint(mask))
        for x := mask; x > 0; x -= x&-x {
            i := bits.TrailingZeros(uint(x))
            if (mask-(1<<i)) & req[i] == req[i] {
                if d := dp(mask-(1<<i)); d != -1 {
                    ret = max(ret, d + score[i] * cnt)
                }
            }
        }
        memo[mask] = ret
        vis[mask] = true
        return ret
    }
    return dp((1<<n)-1)
}