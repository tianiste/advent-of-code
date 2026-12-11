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

	topThree := TopThree(numsMap)

	product := 1

	for _, entry := range topThree {
		n, err := strconv.Atoi(entry.Key)
		if err != nil {
			log.Fatal(err)
		}
		product *= n
	}

	fmt.Println(product)
}

type Entry struct {
	Key   string
	Count int
}

func TopThree(counts map[string]int) []Entry {
	entries := make([]Entry, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, Entry{Key: k, Count: v})
	}

	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(b.Count, a.Count)
	})

	if len(entries) > 3 {
		return entries[:3]
	}

	return entries
}
