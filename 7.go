package main
import ( "fmt"; "sync"; "time")

type Store struct {
 items map[string]int
 mutex sync.Mutex}

func main() {
 store := &Store{items: make(map[string]int)}
 var wg sync.WaitGroup
 
 wg.Add(1)
 go func() {
  defer wg.Done()
  for i := 0; i < 3; i++ {
   store.mutex.Lock()
   store.items["яблоко зелёное"] += 10
   fmt.Printf("Добавили яблоки зелёные(как у папича): %d\n", store.items["яблоко зелёнок"])
   store.mutex.Unlock()
   time.Sleep(100 * time.Millisecond)
   }
  }()

 wg.Add(1)
 go func() {
  defer wg.Done()
  for i := 0; i < 3; i++ {
   store.mutex.Lock()
   if store.items["яблоко зелёное"] > 0 {
    store.items["яблоко зелёное"] -= 5
    fmt.Printf("Продали яблоки зелёные: %d\n", store.items["яблоко зелёное"])
   } else {
    fmt.Println("Яблок (зелёных как у папича) нет!")
   }
   store.mutex.Unlock()
   time.Sleep(150 * time.Millisecond)
  }
 }()
 
 wg.Wait()
 fmt.Printf("Осталось яблок зелёных: %d\n", store.items["яблоко зелёное"])
}