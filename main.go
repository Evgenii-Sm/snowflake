package anagrams

import (
	"anagram/handler"
	"fmt"
)

func main() {
	words := []string{"abba", "baba", "bbaa", "cd", "cd"}
	fmt.Println(handler.RemoveAnagrams(words))
}
