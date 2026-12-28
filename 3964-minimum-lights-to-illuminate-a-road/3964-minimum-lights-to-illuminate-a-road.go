func minLights(lights []int) int {
    n := len(lights)
    arr := make([]int, n+1)
    ans := 0
    for i := 0; i < n; i++ {
        if lights[i] == 0 { continue }
        l, r := max(0, i-lights[i]), min(n-1, i+lights[i])
        arr[l]++
        arr[r+1]--
    }
    for i := 0; i < n; i++ {
        if i-1 >= 0 { arr[i] += arr[i-1] }
        if arr[i] == 0 {
            ans++
            arr[i]++
            arr[min(n-1, i+2)+1]--
        }
    }
    return ans
}