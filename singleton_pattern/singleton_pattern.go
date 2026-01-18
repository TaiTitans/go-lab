package main

// Implement singleton pattern

import (
	"fmt"
	"sync"
)

type singleton struct {
	mu   sync.RWMutex
	data string // made field private
}

var instance *singleton
var once sync.Once

func GetInstance() *singleton {
	once.Do(func() {
		instance = &singleton{data: "Initial Data"}
	})
	return instance
}

func (s *singleton) SetData(data string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = data
}

func (s *singleton) GetData() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data
}

func main() {
	s1 := GetInstance()
	s2 := GetInstance()

	fmt.Println("Initial data:", s1.GetData())

	s1.SetData("New Data")

	fmt.Println("s1:", s1.GetData())
	fmt.Println("s2:", s2.GetData())
}
