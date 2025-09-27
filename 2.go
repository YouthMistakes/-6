package main
import("fmt";"sync";"time")
var ( cache = make(map[string]string)
	  mu = sync.RWMutex{})
func get(key string) string {
	mu.RLock()
	value := cache[key]
	mu.RUnlock()
	return value }
	
func set(key, value string) {
	mu.Lock()
	cache[key] = value
	fmt.Println("Обновлено:", key, "=", value)
	mu.Unlock() }

func main() {
	set("Имя","Александр")
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for z := 0; z < 5; z++ {
				fmt.Printf("Читатель %d: %s\n", id, get("Имя"))
				time.Sleep(300* time.Millisecond)
			}
		}(i)
	}
	time.Sleep(1 * time.Second)
	set("Имя","Славка")
	wg.Wait()
	fmt.Printf("Итог:%v\n", get("Имя"))
}