func maxRectangleArea(points [][]int) int {
    n := len(points)
    m := make(map[[2]int]int, n)
    ans := -1
    for i := 0; i < n; i++ {
        m[[2]int{points[i][0], points[i][1]}] = i
    }
    for i, ix, iy := 0, 0, 0; i < n; i++ {
        ix, iy = points[i][0], points[i][1]
        for j, jx, jy := 0, 0, 0; j < n; j++ {
            jx, jy = points[j][0], points[j][1]
            if ix < jx && iy < jy {
                a, oka := m[[2]int{ix,jy}]
                b, okb := m[[2]int{jx,iy}]
                if !oka || !okb { continue }
                valid := true
                for k := 0; k < n; k++ {
                    if k == i || k == j || k == a || k == b { continue }
                    if ix <= points[k][0] && points[k][0] <= jx && iy <= points[k][1] && points[k][1] <= jy {
                        valid = false
                    }
                }
                if valid { ans = max(ans, (jx-ix)*(jy-iy)) }
            }
        }
    }
    return ans
}