package main
import (
	"fmt"
	"time"
)

func main(){
	start:=time.Now()
	jobs := make(chan int, 10)
	results := make(chan string, 10)
	numberOfJobs := 10
	for i:=1;i<=3;i++{
		go worker(i,jobs,results)
		// very beautiful logic, we FanOut 3 goroutines workers
	}
	for j:=0;j<numberOfJobs;j++ {
		jobs <- 35 + (j % 6) // sends 35..40
		// now in the jobs channel we send these requirements
	}
	close(jobs)
	for i:=0;i<numberOfJobs;i++ {
		fmt.Println(<-results)
	}
	fmt.Printf("Done in %v\n", time.Since(start))
	// now when the go workers were fanned out the job queue was actually emtpy 
	// so they were created and went asleep, then we pushed we numbers to work,
	// so go scheduler GMP assigns that worker1 to the first job, then simlarly 
	// for the others, when one worker is done it waits for it to be assigned that
	// job, 
	/*
	Worker Pool (Fan-Out / Fan-In) Internals:

	1. Fan-Out & Buffered Queue:
	- main() spawns 3 worker goroutines and immediately pushes all 10 jobs into
		the buffered `jobs` channel (cap 10), then calls close(jobs).
	- Because `jobs` is buffered, main() usually fills and closes it before the
		workers even get scheduled. close(jobs) does NOT clear the buffer; it just
		signals workers to exit their `range` loop once the buffer is drained.

	2. Dynamic Load Balancing (Pull Model):
	- Each worker actively pulls one job at a time via `for i := range jobs`.
	- The channel's internal mutex (`hchan`) guarantees every job is handed to
		exactly one worker with zero duplicates or race conditions.
	- When a worker finishes a job, it immediately loops back to pull the next
		available item until `jobs` is empty and closed.

	3. Why Worker Order Was Identical Across Runs:
	- GMP `runnext` slot: Go's scheduler places the most recently spawned
		goroutine into a 1-slot fast-path (`runnext`) on the current processor (P).
		Worker 1 -> kicked by Worker 2 -> kicked by Worker 3.
		Execution order: Worker 3 -> Worker 1 -> Worker 2.
	- Deterministic CPU work: fibo(35..40) has large exponential time gaps:
		* Worker 3 (35) finishes first -> grabs 38
		* Worker 1 (36) finishes second -> grabs 39
		* Worker 2 (37) finishes third -> grabs 40 (heaviest, finishes last)
	*/
}

func fibo(n int) int{
	if n<=1{
		return n
	}
	return fibo(n-1)+fibo(n-2)
}

func worker(id int, jobs <-chan int, results chan<- string){
	for i := range jobs{
		ans := fibo(i)
		results <- fmt.Sprintf("Worker %d | fibo(%d) = %d", id, i, ans)
	}
}