package main

import (
	"fmt"
	"sync"
)

type Cinema struct {
	seats []bool
	mu    sync.Mutex
}

func NewCinema() *Cinema {
	return &Cinema{
		seats: make([]bool, 38),
	}
}

func (c *Cinema) Book(seat int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if seat < 1 || seat > len(c.seats) {
		return fmt.Errorf("место %d не существует", seat)
	}

	if c.seats[seat-1] {
		return fmt.Errorf("место %d уже забронировано", seat)
	}

	c.seats[seat-1] = true
	return nil
}

func main() {
	cinema := NewCinema()
	var wg sync.WaitGroup
	bookingSeats := []int{5, 10, 5, 20, 20, 38, 41}

	for _, seat := range bookingSeats {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			err := cinema.Book(s)
			if err != nil {
				fmt.Printf("Ошибка при бронировании места %d: %s\n", s, err)
			} else {
				fmt.Printf("Место %d успешно забронировано\n", s)
			}
		}(seat)
	}
	wg.Wait()
}
