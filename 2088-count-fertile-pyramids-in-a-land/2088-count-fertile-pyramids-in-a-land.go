func countPyramids(grid [][]int) int {
    n := len(grid)
    m := len(grid[0])
    solve := func() int {
        tl := make([][]int, n)
        tr := make([][]int, n)
        dp := make([][]int, n)
        ret := 0
        for i := 0; i < n; i++ {
            tl[i] = make([]int, m)
            tr[i] = make([]int, m)
            dp[i] = make([]int, m)
        }
        for i := 0; i < n; i++ {
            for j := 0; j < m; j++ {
                if grid[i][j] == 0 { continue }
                tl[i][j] = 1
                tr[i][j] = 1
                if i-1 >= 0 && j-1 >= 0 { tl[i][j] += tl[i-1][j-1] }
                if i-1 >= 0 && j+1 < m { tr[i][j] += tr[i-1][j+1] }
                dp[i][j] = 1
                if i-1 >= 0 { dp[i][j] = min(dp[i-1][j] + 1, tl[i][j], tr[i][j]) }
                if dp[i][j] > 1 { ret += dp[i][j] - 1 }
            }
        }
        return ret
    }
    ans := 0
    ans += solve()
    for i1, i2 := 0, n-1; i1 < i2; {
        for j := 0; j < m; j++ {
            grid[i1][j], grid[i2][j] = grid[i2][j], grid[i1][j]
        }
        i1++
        i2--
    }
    ans += solve()
    return ans
}