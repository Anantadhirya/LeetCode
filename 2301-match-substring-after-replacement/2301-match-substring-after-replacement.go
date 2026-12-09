func matchReplacement(s string, sub string, mappings [][]byte) bool {
    n := len(s)
    m := len(sub)
    tmp := sub + "#" + s
    z := make([]int, n+m+1)
    mp := make(map[[2]byte]struct{}, len(mappings))
    for _, i := range mappings { mp[[2]byte{i[0],i[1]}] = struct{}{} }
    match := func(from byte, to byte, flex bool) bool {
        _, ok := mp[[2]byte{from, to}]
        // fmt.Println(string(from), string(to), from == to || ok)
        return from == to || (flex && ok)
    }
    for i, l, r := 1, 0, 0; i < n+m+1; i++ {
        if i < r { z[i] = min(r-i, z[i-l]) }
        // fmt.Println(string(tmp[i]), z[i], l, r)
        for i+z[i] < n+m+1 && match(tmp[z[i]], tmp[i+z[i]], i+z[i] >= m+1) { z[i]++ }
        if i+z[i] > r { l, r = i, i+z[i] }
    }
    // fmt.Println(tmp)
    // fmt.Println(z)
    for i := m+1; i < n+m+1; i++ {
        if z[i] == m { return true }
    }
    return false
}