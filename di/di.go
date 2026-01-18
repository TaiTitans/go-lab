package main

// Implement dependency injection pattern
// Use struct to inject dependencies
// inject implementation runtime

import "fmt"

type Service interface {
	GetName() string
}
type ServiceA struct{}

func (s ServiceA) GetName() string {
	return "ServiceA"
}

type ServiceB struct{}

func (s ServiceB) GetName() string {
	return "ServiceB"
}

type Consumer struct {
	service Service
}

func (c *Consumer) UseService() {
	fmt.Println("Using", c.service.GetName())
}
func NewConsumer(service Service) *Consumer {
	return &Consumer{service: service}
}
func main() {
	consumerA := NewConsumer(ServiceA{})
	consumerA.UseService()
	consumerB := NewConsumer(ServiceB{})
	consumerB.UseService()
}
