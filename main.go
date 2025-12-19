// Name: Abhidev, Surname: Sreeragam Nair, StudentID: 241ABD110

package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: gosort -r N | gosort -i input.txt | gosort -d incoming")
		os.Exit(1)
	}

	flag := os.Args[1]
	switch flag {
	case "-r":
		if len(os.Args) != 3 {
			fmt.Println("Error: -r requires exactly one argument N")
			os.Exit(1)
		}
		N, err := strconv.Atoi(os.Args[2])
		if err != nil || N < 10 {
			fmt.Println("Error: N must be an integer >= 10")
			os.Exit(1)
		}
		nums := generateRandom(N)
		processAndPrint(nums)
	case "-i":
		if len(os.Args) != 3 {
			fmt.Println("Error: -i requires exactly one argument input.txt")
			os.Exit(1)
		}
		filename := os.Args[2]
		nums, err := readFromFile(filename)
		if err != nil {
			fmt.Printf("Error reading file: %v\n", err)
			os.Exit(1)
		}
		if len(nums) < 10 {
			fmt.Println("Error: File must contain at least 10 valid integers")
			os.Exit(1)
		}
		processAndPrint(nums)
	case "-d":
		if len(os.Args) != 3 {
			fmt.Println("Error: -d requires exactly one argument directory")
			os.Exit(1)
		}
		dirname := os.Args[2]
		err := processDirectory(dirname)
		if err != nil {
			fmt.Printf("Error processing directory: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Println("Error: Invalid flag. Use -r, -i, or -d")
		os.Exit(1)
	}
}

func generateRandom(N int) []int {
	seed := time.Now().UnixNano()
	src := rand.NewSource(seed)
	r := rand.New(src)
	nums := make([]int, N)
	for i := range nums {
		nums[i] = r.Intn(1000000)
	}
	return nums
}

func readFromFile(filename string) ([]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var nums []int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid integer: %s", line)
		}
		nums = append(nums, num)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nums, nil
}

func processAndPrint(nums []int) {
	fmt.Println("Original numbers (unsorted):")
	fmt.Println(nums)

	chunks := createChunks(nums)
	fmt.Println("\nChunks before sorting:")
	for i, chunk := range chunks {
		fmt.Printf("Chunk %d: %v\n", i+1, chunk)
	}

	sortChunksConcurrently(chunks)

	fmt.Println("\nChunks after sorting:")
	for i, chunk := range chunks {
		fmt.Printf("Chunk %d: %v\n", i+1, chunk)
	}

	merged := mergeChunks(chunks)
	fmt.Println("\nFinal merged sorted result:")
	fmt.Println(merged)
}

func createChunks(nums []int) [][]int {
	n := len(nums)
	chunksCount := int(math.Ceil(math.Sqrt(float64(n))))
	if chunksCount < 4 {
		chunksCount = 4
	}
	chunkSize := n / chunksCount
	remainder := n % chunksCount

	var chunks [][]int
	start := 0
	for i := 0; i < chunksCount; i++ {
		size := chunkSize
		if i < remainder {
			size++
		}
		chunks = append(chunks, nums[start:start+size])
		start += size
	}
	return chunks
}

func sortChunksConcurrently(chunks [][]int) {
	var wg sync.WaitGroup
	for i := range chunks {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sort.Ints(chunks[idx])
		}(i)
	}
	wg.Wait()
}

type item struct {
	val      int
	chunkIdx int
	idx      int
}

type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].val < h[j].val }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x interface{}) {
	*h = append(*h, x.(item))
}

func (h *minHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func mergeChunks(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	if len(chunks) == 1 {
		return chunks[0]
	}

	h := &minHeap{}
	heap.Init(h)
	for i, chunk := range chunks {
		if len(chunk) > 0 {
			heap.Push(h, item{chunk[0], i, 0})
		}
	}

	var result []int
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		result = append(result, it.val)
		it.idx++
		if it.idx < len(chunks[it.chunkIdx]) {
			heap.Push(h, item{chunks[it.chunkIdx][it.idx], it.chunkIdx, it.idx})
		}
	}
	return result
}

func processDirectory(dirname string) error {
	files, err := filepath.Glob(filepath.Join(dirname, "*.txt"))
	if err != nil {
		return err
	}

	firstname := "Abhidev"
	surname := "Sreeragam_Nair"
	studentID := "241ABD110"
	outputDir := dirname + "_sorted_" + firstname + "_" + surname + "_" + studentID

	err = os.Mkdir(outputDir, 0755)
	if err != nil {
		return err
	}

	for _, file := range files {
		nums, err := readFromFile(file)
		if err != nil {
			return fmt.Errorf("error reading %s: %v", file, err)
		}
		if len(nums) < 10 {
			return fmt.Errorf("file %s must contain at least 10 valid integers", file)
		}

		chunks := createChunks(nums)
		sortChunksConcurrently(chunks)
		sorted := mergeChunks(chunks)

		base := filepath.Base(file)
		outputFile := filepath.Join(outputDir, base)
		err = writeToFile(outputFile, sorted)
		if err != nil {
			return fmt.Errorf("error writing %s: %v", outputFile, err)
		}
	}
	return nil
}

func writeToFile(filename string, nums []int) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, num := range nums {
		fmt.Fprintln(file, num)
	}
	return nil
}
