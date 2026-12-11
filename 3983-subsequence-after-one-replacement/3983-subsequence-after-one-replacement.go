func canMakeSubsequence(s string, t string) bool {
    n := len(s)
    arr1 := make([]int, n)
    arr2 := make([]int, n)
    for i := 0; i < n; i++ {
        arr1[i] = -1
        arr2[i] = -1
    }
    m := len(t)
    for i, j := 0, 0; i < m; i++ {
        if j < n && s[j] == t[i] {
            arr1[j] = i
            j++
        }
    }
    for i, j := m-1, n-1; i >= 0; i-- {
        if j >= 0 && s[j] == t[i] {
            arr2[j] = i
            j--
        }
    }
    // 0 replacement
    if arr1[n-1] != -1 { return true }
    // 1 replacement
    for i, l, r := 0, 0, 0; i < n; i++ {
        if i-1 >= 0 && arr1[i-1] == -1 || i+1 < n && arr2[i+1] == -1 { continue }
        if i-1 >= 0 { l = arr1[i-1] } else { l = -1 }
        if i+1 < n { r = arr2[i+1] } else { r = m }
        if l+2 <= r {
            return true
        }
    }
    return false
}