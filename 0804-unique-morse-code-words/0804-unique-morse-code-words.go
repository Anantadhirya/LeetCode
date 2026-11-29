func uniqueMorseRepresentations(words []string) int {
    m := []string{".-","-...","-.-.","-..",".","..-.","--.","....","..",".---","-.-",".-..","--","-.","---",".--.","--.-",".-.","...","-","..-","...-",".--","-..-","-.--","--.."}
    tmp := make([]rune, 400)
    morse := ""
    l := 0
    s := make(map[string]struct{}, len(words))
    for _, word := range words {
        l = 0
        for _, ch := range word {
            morse = m[int(ch-'a')]
            for _, i := range morse {
                tmp[l] = i
                l++
            }
        }
        s[string(tmp[:l])] = struct{}{}
    }
    return len(s)
}