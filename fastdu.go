package main

import (
	"container/heap"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Entry struct {
	Path string
	Size int64
}

type MinHeap []Entry

func (h MinHeap) Len() int            { return len(h) }
func (h MinHeap) Less(i, j int) bool  { return h[i].Size < h[j].Size }
func (h MinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x interface{}) { *h = append(*h, x.(Entry)) }
func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

var (
	dirSizesMap = make(map[string]int64)
	fileHeap    = &MinHeap{}
	muFiles     sync.Mutex
	muSizes     sync.Mutex
	count       int64
	topLimit    int
)

func formatSize(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func worker(tasks chan string, doneWg *sync.WaitGroup, root string) {
	for path := range tasks {
		scanDir(path, tasks, doneWg, root)
		doneWg.Done()
	}
}

func scanDir(path string, tasks chan string, doneWg *sync.WaitGroup, root string) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return
	}

	var localSize int64
	var localFiles []Entry

	for _, d := range entries {
		fullPath := filepath.Join(path, d.Name())
		if d.IsDir() {
			doneWg.Add(1)
			select {
			case tasks <- fullPath:
			default:
				scanDir(fullPath, tasks, doneWg, root)
				doneWg.Done()
			}
		} else {
			info, err := d.Info()
			if err != nil {
				continue
			}
			sz := info.Size()
			localSize += sz
			localFiles = append(localFiles, Entry{Path: fullPath, Size: sz})
		}
	}

	atomic.AddInt64(&count, int64(len(localFiles))+1)

	if len(localFiles) > 0 {
		muFiles.Lock()
		for _, f := range localFiles {
			if fileHeap.Len() < topLimit {
				heap.Push(fileHeap, f)
			} else if f.Size > (*fileHeap)[0].Size {
				heap.Pop(fileHeap)
				heap.Push(fileHeap, f)
			}
		}
		muFiles.Unlock()
	}

	if localSize > 0 {
		muSizes.Lock()
		curr := path
		for {
			dirSizesMap[curr] += localSize
			if curr == root {
				break
			}
			parent := filepath.Dir(curr)
			if parent == curr {
				break
			}
			curr = parent
		}
		muSizes.Unlock()
	}
}

func main() {
	pFlag := flag.String("p", "", "")
	nFlag := flag.Int("n", 0, "")
	flag.Parse()

	args := flag.Args()
	path := *pFlag
	if path == "" && len(args) > 0 {
		path = args[0]
	}
	if path == "" {
		path, _ = os.Getwd()
	}
	path, _ = filepath.Abs(filepath.Clean(path))

	topLimit = *nFlag
	if topLimit <= 0 {
		if len(args) > 1 {
			fmt.Sscanf(args[1], "%d", &topLimit)
		}
	}
	if topLimit <= 0 {
		topLimit = 20
	}

	heap.Init(fileHeap)
	start := time.Now()
	tasks := make(chan string, 100000)
	var workerWg sync.WaitGroup
	var doneWg sync.WaitGroup

	numWorkers := runtime.NumCPU() * 2
	for i := 0; i < numWorkers; i++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			worker(tasks, &doneWg, path)
		}()
	}

	doneWg.Add(1)
	tasks <- path

	go func() {
		doneWg.Wait()
		close(tasks)
	}()

	workerWg.Wait()

	var final []Entry
	for fileHeap.Len() > 0 {
		final = append(final, heap.Pop(fileHeap).(Entry))
	}

	muSizes.Lock()
	folderHeap := &MinHeap{}
	heap.Init(folderHeap)
	for p, s := range dirSizesMap {
		if folderHeap.Len() < topLimit {
			heap.Push(folderHeap, Entry{Path: p, Size: s})
		} else if s > (*folderHeap)[0].Size {
			heap.Pop(folderHeap)
			heap.Push(folderHeap, Entry{Path: p, Size: s})
		}
	}
	muSizes.Unlock()

	for folderHeap.Len() > 0 {
		final = append(final, heap.Pop(folderHeap).(Entry))
	}

	sort.Slice(final, func(i, j int) bool { return final[i].Size > final[j].Size })

	fmt.Printf("\n--- ТОП %d ---\n", topLimit)
	for i := 0; i < len(final) && i < topLimit; i++ {
		fmt.Printf("%-15s %s\n", formatSize(final[i].Size), final[i].Path)
	}
	fmt.Printf("\nDone in %v (Processed %d objects)\n", time.Since(start), atomic.LoadInt64(&count))
}
