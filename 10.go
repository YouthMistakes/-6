package main

import (
	"fmt"
	"sync"
)

type errorCollector struct {
	mu     sync.Mutex
	errors []error
}

func (ec *errorCollector) add(err error) {
	if err == nil {
		return
	}
	ec.mu.Lock()
	defer ec.mu.Unlock()
	ec.errors = append(ec.errors, err)
}

func (ec *errorCollector) getAll() []error {
	ec.mu.Lock()
	defer ec.mu.Unlock()
	return ec.errors
}

func stage(name string, data <-chan int, out chan<- int, ec *errorCollector, wg *sync.WaitGroup) {
	const workers = 3
	var stageWg sync.WaitGroup
	stageWg.Add(workers)

	for i := 0; i < workers; i++ {
		go func(id int) {
			defer stageWg.Done()
			for v := range data {
				if v < 0 {
					ec.add(fmt.Errorf("%s worker %d: получено отрицательное число %d", name, id, v))
					continue
				}
				out <- v * 2
			}
		}(i)
	}

	go func() {
		stageWg.Wait()
		close(out)
		wg.Done()
	}()
}

func main() {
	ec := &errorCollector{}
	input := make(chan int)
	stage1out := make(chan int)
	stage2out := make(chan int)

	var pipelineWg sync.WaitGroup
	pipelineWg.Add(2)

	stage("Stage1", input, stage1out, ec, &pipelineWg)
	stage("Stage2", stage1out, stage2out, ec, &pipelineWg)

	go func() {
		for v := range stage2out {
			fmt.Println("Результат:", v)
		}
	}()

	go func() {
		inputs := []int{1, 2, -3, 4, -5, 6}
		for _, v := range inputs {
			input <- v
		}
		close(input)
	}()

	pipelineWg.Wait()

	errs := ec.getAll()
	if len(errs) > 0 {
		fmt.Println("Обнаружены ошибки:")
		for _, err := range errs {
			fmt.Println(" -", err)
		}
	} else {
		fmt.Println("Ошибок не обнаружено")
	}
}
