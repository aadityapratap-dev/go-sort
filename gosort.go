// Aadityapratap Baghel 241ADB122
// AI citation: Gemini AI, link: https://share.gemini.google/8Xbe28JAFjjM
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Aadityapratap"
	StudentSurname = "Baghel"
	StudentID      = "241ADB122"
)

// ChunkCount gives ceil(sqrt(n)), but never less than 4.
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}
	// start from the float square root, then fix it with whole numbers
	// because float rounding can be off by one for big n
	k := int(math.Sqrt(float64(n)))
	for k*k < n {
		k++
	}
	for k > 1 && (k-1)*(k-1) >= n {
		k--
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks cuts nums into exactly k chunks, keeping the order.
// The bigger chunks come first, so sizes differ by at most 1.
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return [][]int{}
	}
	chunks := make([][]int, 0, k)
	size := len(nums) / k
	extra := len(nums) % k // this many chunks get one more number
	start := 0
	for i := 0; i < k; i++ {
		length := size
		if i < extra {
			length++
		}
		// copy the numbers so chunks never share memory with nums
		chunk := make([]int, length)
		copy(chunk, nums[start:start+length])
		chunks = append(chunks, chunk)
		start += length
	}
	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice.
// a and b stay as they are.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if b[j] < a[i] {
			result = append(result, b[j])
			j++
		} else {
			result = append(result, a[i])
			i++
		}
	}
	// one of them is used up, add what is left of the other
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	// merging pairs round after round is a lot faster than adding chunk
	// after chunk to one big slice, which copies the big slice every time
	current := make([][]int, len(chunks))
	copy(current, chunks)
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i+1 < len(current); i += 2 {
			next = append(next, MergeTwo(current[i], current[i+1]))
		}
		if len(current)%2 == 1 {
			next = append(next, current[len(current)-1])
		}
		current = next
	}
	// merge with nothing to get a copy, so the result is never one of the inputs
	return MergeTwo(current[0], nil)
}

// SortChunks sorts every chunk in its own goroutine and waits for all of them.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before the goroutine starts, not inside it
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort puts it all together and does not change nums.
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k) // these are copies, so nums is safe
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line.
// Blank lines are skipped but still counted for the line number.
func ParseNumbers(text string) ([]int, error) {
	numbers := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, n)
	}
	return numbers, nil
}
