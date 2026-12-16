// Remzi Kutlu 251ADB069
// Resources used: ChatGPT, assignment instructions,
// https://pkg.go.dev/math#Sqrt
// https://pkg.go.dev/math#Ceil
// https://go.dev/tour/moretypes/8
// https://pkg.go.dev/sync#WaitGroup
// https://pkg.go.dev/strings#Split
// https://pkg.go.dev/strings#TrimSpace
// https://pkg.go.dev/strconv#Atoi
// https://pkg.go.dev/fmt#Errorf
// https://chatgpt.com/share/6b2238ca-05f8-83ed-8cec-818900a4a6e1

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Remzi"
	StudentSurname = "Kutlu"
	StudentID      = "251ADB069"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4. (grade 4)
// Source: Go math documentation, ChatGPT.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	count := int(math.Ceil(math.Sqrt(float64(n))))

	if uint64(count)*uint64(count) < uint64(n) {
		count++
	}

	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first. (grade 5)
// Source: A Tour of Go, ChatGPT.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := base

		if i < extra {
			size++
		}

		end := start + size
		chunks[i] = nums[start:end:end]
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice. (grade 6)
// Source: Assignment instructions, ChatGPT.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice. (grade 7)
// Source: ChatGPT.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	if len(chunks) == 1 {
		return MergeTwo(nil, chunks[0])
	}

	mid := len(chunks) / 2
	left := MergeAll(chunks[:mid])
	right := MergeAll(chunks[mid:])

	return MergeTwo(left, right)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished. (grade 8)
// Source: Go sync documentation, assignment example, ChatGPT.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change. (grade 9)
// Source: Assignment instructions, ChatGPT.
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// Source: Go strings, strconv and fmt documentation, ChatGPT.
func ParseNumbers(text string) ([]int, error) {
	var nums []int

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q", i+1, line,
			)
		}

		nums = append(nums, n)
	}

	return nums, nil
}
