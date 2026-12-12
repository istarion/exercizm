package anagram

func Detect(subject string, candidates []string) []string {
	wordMap := make(map[rune]int, 0)
	for _, r := range subject {
		wordMap[r]++
	}
	result := make([]string, 0)
	for _, c := range candidates {
		if len(c) != len(subject) {
			continue
		}
		cMap := make(map[rune]int, 0)
		for _, r := range c {
			cMap[r]++
		}
		for r, cnt := range wordMap {
			if cMap[r] != cnt {
				continue
			}
		}
		result = append(result, c)
	}
	return result
}
