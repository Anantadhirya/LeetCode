func arrayChange(nums []int, operations [][]int) []int {
    n := len(nums)
    pos := make(map[int]int, len(nums) + len(operations))
    for i := 0; i < n; i++ {
        pos[nums[i]] = i
    }
    for _, op := range operations {
        idx := pos[op[0]]
        nums[idx] = op[1]
        pos[op[0]] = -1
        pos[op[1]] = idx
    }
    return nums
}