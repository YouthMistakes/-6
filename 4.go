package main
import ( "fmt"; "time";"sync";"math/rand")
func main()  {
	rand.Seed(time.Now().UnixNano())
	votes:= make(map[string]int)
	var mu sync.Mutex
	candidates:= []string{"Додепов","Максвинов","Хомяченко"}
	var wg sync.WaitGroup
	fmt.Println("Подсчёт голосов")
	for i:=0; i<3; i++ {
		wg.Add(1)
		go func (id int) {
			defer wg.Done()
			for j:=0; j<5; j++ {		
				candidate:= candidates[rand.Intn(len(candidates))]
				mu.Lock()
				votes[candidate]++
				fmt.Printf("Горутина %d:голос за %s\n",id, candidate)
				mu.Unlock()
				time.Sleep(time.Millisecond * 50)
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("\n Результаты")
	mu.Lock()
	for candidate, count:= range votes {
		fmt.Printf("%s:%d глосов\n", candidate,count)
	}
	mu.Unlock()
}