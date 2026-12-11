package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	numsMap := map[string]int{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		numsMap[line] += 1
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("topThree: %d\n", Product(TopThree(numsMap)))
	fmt.Printf("leastThree: %d\n", Product(LeastThree(numsMap)))
}

type Entry struct {
	Key   string
	Count int
}

func Product(entries []Entry) int {
	product := 1
	for _, entry := range entries {
		n, err := strconv.Atoi(entry.Key)
		if err != nil {
			log.Fatal(err)
		}
		product *= n
	}
	return product
}

func toEntries(counts map[string]int) []Entry {
	entries := make([]Entry, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, Entry{Key: k, Count: v})
	}
	return entries
}

func firstThree(entries []Entry) []Entry {
	if len(entries) > 3 {
		return entries[:3]
	}
	return entries
}

func TopThree(counts map[string]int) []Entry {
	entries := toEntries(counts)
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(b.Count, a.Count)
	})
	return firstThree(entries)
}

func LeastThree(counts map[string]int) []Entry {
	entries := toEntries(counts)
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(a.Count, b.Count)
	})
	return firstThree(entries)
}
