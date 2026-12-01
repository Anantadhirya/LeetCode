func nthUglyNumber(nn int, aa int, bb int, cc int) int {
    l, r, mid := 1, int(2e9), 0
    ans := -1
    n, a, b, c := int64(nn), int64(aa), int64(bb), int64(cc)
    gcd := func(a, b int64) int64 {
        for a != 0 {
            a, b = b%a, a
        }
        return b
    }
    lcm := func(a, b int64) int64 {
        return a*b/gcd(a,b)
    }
    check := func(x int64) int64 {
        ab := lcm(a, b)
        ac := lcm(a, c)
        bc := lcm(b, c)
        abc := lcm(ab, c)
        return x/a + x/b + x/c - x/ab - x/ac - x/bc + x/abc
    }
    for l <= r {
        mid = (l+r)/2
        if check(int64(mid)) >= n {
            ans = mid
            r = mid - 1
        } else { l = mid + 1 }
    }
    return ans
}