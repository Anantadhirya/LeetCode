func possiblyEquals(s1 string, s2 string) bool {
    n := len(s1)
    m := len(s2)
    memo := make(map[[3]int]bool)
    isdigit := func(x byte) bool { return '0' <= x && x <= '9' }
    isalpha := func(x byte) bool { return 'a' <= x && x <= 'z' }
    var dp func(i, j, diff int) bool
    p := []int{1, 10, 100, 1000, 10000}
    dp = func(i, j, diff int) bool {
        if ans, ok := memo[[3]int{i, j, diff}]; ok { return ans }
        ans := false
        if diff == 0 {
            if i == -1 && j == -1 { return true }
            if i == -1 || j == -1 { return false }
            if isalpha(s1[i]) && isalpha(s2[j]) {
                if s1[i] == s2[j] { ans = dp(i-1, j-1, 0) } else { ans = false }
            } else if isdigit(s1[i]) {
                cur := 0
                for k := i; k >= 0 && isdigit(s1[k]) && !ans; k-- {
                    cur = cur + int(s1[k]-'0') * p[i-k]
                    if dp(k-1, j, cur) { ans = true }
                }
            } else if isdigit(s2[j]) {
                cur := 0
                for k := j; k >= 0 && isdigit(s2[k]) && !ans; k-- {
                    cur = cur + int(s2[k]-'0') * p[j-k]
                    if dp(i, k-1, -cur) { ans = true }
                }
            }
        } else {
            if diff > 0 {
                // need to remove diff from s2
                if j == -1 { return false }
                if isalpha(s2[j]) {
                    ans = dp(i, j-1, diff-1)
                } else {
                    cur := 0
                    for k := j; k >= 0 && isdigit(s2[k]) && !ans; k-- {
                        cur = cur + int(s2[k]-'0') * p[j-k]
                        if dp(i, k-1, diff-cur) { ans = true }
                    }
                }
            } else if diff < 0 {
                // need to remove (-diff) from s1
                if i == -1 { return false }
                if isalpha(s1[i]) {
                    ans = dp(i-1, j, diff+1)
                } else {
                    cur := 0
                    for k := i; k >= 0 && isdigit(s1[k]) && !ans; k-- {
                        cur = cur + int(s1[k]-'0') * p[i-k]
                        if dp(k-1, j, diff+cur) { ans = true }
                    }
                }
            }
        }
        memo[[3]int{i, j, diff}] = ans
        return ans
    }
    return dp(n-1, m-1, 0)
}