package anagrams_test

import (
	"anagram/handler"
	"testing"
)

func TestAnagram(t *testing.T) {
	res := handler.RemoveAnagrams([]string{"abba", "baba", "bbaa", "cd", "cd"})
	if res == nil {
		t.Errorf("Expected string value")
	}
}
