package main
import (
	"fmt"
	// "time"
	"sync"
)
type SafeCache struct {
	mu   sync.RWMutex
	data map[string]int
}
func main(){
	cache := &SafeCache{
		data: make(map[string]int),
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		cache.setValue("score", 42)
	}()
	for i:=1;i<=5;i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Reader %d saw: %d\n", id, cache.getValue("score"))
		}(i)
	}
	wg.Wait()
}
func (s *SafeCache)setValue(key string,val int){
	s.mu.Lock()
	s.data[key]=val
	s.mu.Unlock()
}
func (s * SafeCache)getValue(key string) int{
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[key]
}