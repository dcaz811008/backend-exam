package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Employee struct {
	ID int
}

type Item interface {
	Process()
	Name() string
	ID() int
	Duration() time.Duration
}

// --- 三種物品 ---

type Item1 struct {
	id  int
	dur time.Duration
}

func (i *Item1) Process()               { time.Sleep(i.dur) }
func (i *Item1) Name() string           { return "Item1" }
func (i *Item1) ID() int                { return i.id }
func (i *Item1) Duration() time.Duration { return i.dur }

type Item2 struct {
	id  int
	dur time.Duration
}

func (i *Item2) Process()               { time.Sleep(i.dur) }
func (i *Item2) Name() string           { return "Item2" }
func (i *Item2) ID() int                { return i.id }
func (i *Item2) Duration() time.Duration { return i.dur }

type Item3 struct {
	id  int
	dur time.Duration
}

func (i *Item3) Process()               { time.Sleep(i.dur) }
func (i *Item3) Name() string           { return "Item3" }
func (i *Item3) ID() int                { return i.id }
func (i *Item3) Duration() time.Duration { return i.dur }

// --- 主程式 ---

func main() {
	rand.Seed(time.Now().UnixNano())

	// 產生三種物品，各 10 件；處理時間不同
	items := make([]Item, 0, 30)
	for k := 1; k <= 10; k++ {
		items = append(items, &Item1{id: k, dur: 120 * time.Millisecond})
		items = append(items, &Item2{id: k, dur: 250 * time.Millisecond})
		items = append(items, &Item3{id: k, dur: 400 * time.Millisecond})
	}

	// 隨機打亂處理順序
	rand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})

	// 透過 interface (Item) 來傳遞物品：jobs channel
	jobs := make(chan Item)

	// 五個員工：每個 goroutine 一次只會處理一個物品（因為同步從 channel 取）
	const workerCount = 5
	var wg sync.WaitGroup

	// 統計：每個員工處理數量
	counts := make([]int, workerCount)
	var countsMu sync.Mutex

	start := time.Now()

	for i := 0; i < workerCount; i++ {
		emp := Employee{ID: i + 1}
		wg.Add(1)

		go func(e Employee) {
			defer wg.Done()

			for it := range jobs {
				fmt.Printf("[%s] employee=%d START  %s#%d (dur=%s)\n",
					time.Now().Format("15:04:05.000"),
					e.ID,
					it.Name(),
					it.ID(),
					it.Duration(),
				)

				it.Process()

				fmt.Printf("[%s] employee=%d FINISH %s#%d\n",
					time.Now().Format("15:04:05.000"),
					e.ID,
					it.Name(),
					it.ID(),
				)

				// 統計
				countsMu.Lock()
				counts[e.ID-1]++
				countsMu.Unlock()
			}
		}(emp)
	}

	// 餵任務
	go func() {
		for _, it := range items {
			jobs <- it
		}
		close(jobs)
	}()

	// 等全部處理完
	wg.Wait()

	total := time.Since(start)

	fmt.Println("--------------------------------------------------")
	fmt.Printf("Total items: %d\n", len(items))
	fmt.Printf("Total processing time (wall clock): %s\n", total)

	for i, c := range counts {
		fmt.Printf("Employee %d processed: %d items\n", i+1, c)
	}
}