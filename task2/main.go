package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

func Tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool{
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func BuildIndex(titles map[int]string) map[string][]int {
	index := make(map[string][]int)
	for id, title := range titles {
		seen := make(map[string]bool)
		for _, word := range Tokenize(title) {
			if !seen[word] {
				seen[word] = true
				index[word] = append(index[word], id)
			}
		}
	}
	for _, ids := range index {
		slices.Sort(ids)
	}
	return index
}

func Search(index map[string][]int, query string) []int {
	result := []int{}
	words := Tokenize(query)
	if len(words) == 0 {
		return result
	}
 
	for _, id := range index[words[0]] {
		inAll := true
		for _, word := range words[1:] {
			if _, found := slices.BinarySearch(index[word], id); !found {
				inAll = false
				break
			}
		}
		if inAll {
			result = append(result, id)
		}
	}
	return result
}

func TopWords(index map[string][]int, n int) []string {
	words := make([]string, 0, len(index))
	for word := range index {
		words = append(words, word)
	}
	slices.SortFunc(words, func(a, b string) int {
		if diff := len(index[b]) - len(index[a]); diff != 0 {
			return diff
		}
		return strings.Compare(a, b)
	})
 
	n = max(0, min(n, len(words)))
	top := make([]string, 0, n)
	for _, word := range words[:n] {
		top = append(top, fmt.Sprintf("%s(%d)", word, len(index[word])))
	}
	return top
}

func main() {
	titles := map[int]string{
		1: "Learning Go: Basics and Beyond",
		2: "Concurrency in Go",
		3: "Web Development with Go and Gin",
		4: "Databases for Go Developers",
		5: "Testing Web Applications",
		6: "Go Concurrency Patterns",
	}
	index := BuildIndex(titles)
 
	fmt.Println("distinct words:", len(index))
	fmt.Println(`index["go"]:`, index["go"])
	for _, q := range []string{"go concurrency", "WEB", "gin, go!", "rust", " "} {
		fmt.Printf("search %q: %v\n", q, Search(index, q))
	}
	fmt.Println("top 4:", TopWords(index, 4))
}