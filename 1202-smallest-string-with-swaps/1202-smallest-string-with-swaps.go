func smallestStringWithSwaps(s string, pairs [][]int) string {
    n := len(s)
    par := make([]int, n)
    arr := make([][]byte, n)
    tmp := 0
    for i := 0; i < n; i++ { par[i] = i }
    var fp func(int) int
    fp = func(x int) int {
        if par[x] == x { return x }
        par[x] = fp(par[x])
        return par[x]
    }
    join := func(u, v int) {
        u = fp(u)
        v = fp(v)
        par[u] = v
    }
    for _, i := range pairs {
        join(i[0], i[1])
    }
    for i := range s {
        arr[fp(i)] = append(arr[fp(i)], s[i])
    }
    for i := 0; i < n; i++ {
        if fp(i) == i {
            slices.Sort(arr[i])
        }
    }
    ans := make([]byte, n)
    for i := range s {
        tmp = fp(i)
        ans[i] = arr[tmp][0]
        arr[tmp] = arr[tmp][1:]
    }
    return string(ans)
}