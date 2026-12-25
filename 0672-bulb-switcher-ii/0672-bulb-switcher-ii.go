func flipLights(n int, presses int) int {
    pos := make([]int, 16)
    for i := 0; i < 16; i++ {
        a := (i>>0)&1
        b := (i>>1)&1
        c := (i>>2)&1
        d := (i>>3)&1
        if a + b + c + d > presses { continue }
        if (presses - a - b - c - d) % 2 != 0 { continue }
        tmp := 0
        if a == 1 { tmp ^= 15 }
        if b == 1 { tmp ^= (1<<1) ^ (1<<3) }
        if c == 1 { tmp ^= (1<<0) ^ (1<<2) }
        if d == 1 { tmp ^= (1<<0) ^ (1<<3) }
        if n <= 10 { tmp &= (1<<n)-1 }
        pos[tmp] = 1
    }
    ans := 0
    for _, i := range pos { ans += i }
    return ans
}