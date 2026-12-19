func isPrefixString(s string, words []string) bool {
    cur := make([]rune, 0)
    for len(cur) < len(s) {
        if len(words) == 0 { return false }
        cur = append(cur, []rune(words[0])...)
        words = words[1:]
    }
    return string(cur) == s
}