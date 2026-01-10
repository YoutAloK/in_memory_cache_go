package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"sync"
	"time"
)

var actions = []string{"logged in", "logged out", "created record", "deleted record", "updated account"}

type logItem struct {
	action    string
	timestamp time.Time
}

type User struct {
	id    int
	email string
	logs  []logItem
}

type WorkerPool struct {
	tasks chan User
	wg    sync.WaitGroup
}

func NewWorkerPool(numWorkers int) *WorkerPool {
	pool := &WorkerPool{
		tasks: make(chan User, 200),
	}

	pool.wg.Add(numWorkers)
	for i := 0; i < numWorkers; i++ {
		go pool.worker(i)
	}

	return pool
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()

	for user := range wp.tasks {
		saveUserInfo(user)
	}
}

func (wp *WorkerPool) Submit(user User) {
	wp.tasks <- user
}

func (wp *WorkerPool) Stop() {
	close(wp.tasks)
	wp.wg.Wait()
}

func (u User) getActivityInfo() string {
	capacity := 100 + len(u.logs)*80
	output := make([]byte, 0, capacity)
	
	header := fmt.Sprintf("UID: %d; Email: %s;\nActivity Log:\n", u.id, u.email)
	output = append(output, header...)
	
	for index, item := range u.logs {
		line := fmt.Sprintf("%d. [%s] at %s\n", index, item.action, item.timestamp.Format(time.RFC3339))
		output = append(output, line...)
	}
	
	return string(output)
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())
	
	rand.Seed(time.Now().Unix())
	startTime := time.Now()

	numWorkers := 200
	pool := NewWorkerPool(numWorkers)

	numGenerators := 8
	var genWg sync.WaitGroup
	genWg.Add(numGenerators)
	
	usersPerGenerator := 1000 / numGenerators
	
	for g := 0; g < numGenerators; g++ {
		generatorID := g
		go func() {
			defer genWg.Done()
			
			start := generatorID * usersPerGenerator
			end := start + usersPerGenerator
			if generatorID == numGenerators-1 {
				end = 1000
			}
			
			for i := start; i < end; i++ {
				user := User{
					id:    i + 1,
					email: fmt.Sprintf("user%d@company.com", i+1),
					logs:  generateLogsOptimized(rand.Intn(1000)),
				}
				pool.Submit(user)
			}
		}()
	}

	go func() {
		genWg.Wait()
		pool.Stop()
	}()

	pool.wg.Wait()

	elapsed := time.Since(startTime).Seconds()
	fmt.Printf("DONE! Time Elapsed: %.2f seconds\n", elapsed)
	fmt.Printf("Generated and saved 1000 users with %d workers and %d generators\n", numWorkers, numGenerators)
	fmt.Printf("Speed: %.0f users/second\n", 1000/elapsed)
}

func saveUserInfo(user User) {
	filename := fmt.Sprintf("users/uid%d.txt", user.id)
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	writer := bufio.NewWriterSize(file, 32*1024)
	_, err = writer.WriteString(user.getActivityInfo())
	if err != nil {
		log.Printf("Error writing file for user %d: %v\n", user.id, err)
	}
	writer.Flush()
}

func generateLogsOptimized(count int) []logItem {
	if count == 0 {
		return []logItem{}
	}
	
	logs := make([]logItem, count)
	baseTime := time.Now()
	actionsLen := len(actions)

	for i := 0; i < count; i++ {
		logs[i] = logItem{
			action:    actions[rand.Intn(actionsLen)],
			timestamp: baseTime.Add(-time.Duration(rand.Intn(365*24)) * time.Hour),
		}
	}

	return logs
}