package anagram

import (
	"strings"
	"unicode"
)

func Detect(subject string, candidates []string) []string {
	wordMap := make(map[rune]int, 0)
	for _, r := range subject {
		wordMap[unicode.ToLower(r)]++
	}
	result := make([]string, 0)
candidatesLoop:
	for _, c := range candidates {
		if len(c) != len(subject) {
			continue
		}
		if strings.EqualFold(subject, c) {
			continue
		}
		cMap := make(map[rune]int, 0)
		for _, r := range c {
			cMap[unicode.ToLower(r)]++
		}
		for r, cnt := range wordMap {
			if cMap[r] != cnt {
				continue candidatesLoop
			}
		}
		result = append(result, c)
	}
	return result
}
