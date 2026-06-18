package anagrams

import "fmt"

func main() {
	words := []string{"abba", "baba", "bbaa", "cd", "cd"}
	// Output: ["abba","cd"]
	// "abba", "baba", "bbaa", "cd", "cd"
	//"ab","bc","cb","ab","bc"
	fmt.Println(RemoveAnagrams(words))
}
func RemoveAnagrams(words []string) []string {
	wordmap := make(map[rune]int)
	for i := 0; i < len(words)-1; i++ {
		if len(words[i]) == len(words[i+1]) {
			for _, x := range words[i] {
				wordmap[x]++
			}
			for _, m := range words[i+1] {
				wordmap[m]--
				if wordmap[m] == 0 {
					delete(wordmap, m)
				}
			}
			if len(wordmap) == 0 {
				words = append(words[:i+1], words[i+2:]...)
				i--
			}
		}
		clear(wordmap)
	}
	return words
}
