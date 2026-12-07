func minimumBuckets(hamsters string) int {
    n := len(hamsters)
    arr := []rune(hamsters)
    ans := 0
    for i := 0; i < n; i++ {
        if arr[i] == 'H' {
            if i-1 >= 0 && arr[i-1] == 'X' { continue }
            // try to put
            if i+1 < n && arr[i+1] == '.' {
                arr[i+1] = 'X'
                ans++
            } else if i-1 >= 0 && arr[i-1] == '.' {
                arr[i-1] = 'X'
                ans++
            } else { return -1 } 
        }
    }
    return ans
}