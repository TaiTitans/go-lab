package main

// Implement shape interface use method area, implement circle and rectangle

type Shape interface {
	Area() float32
}

type Circle struct {
	Radius float32
}

type Rectangle struct {
	Width  float32
	Height float32
}

func (c Circle) Area() float32 {
	return 3.14 * c.Radius * c.Radius
}

func (r Rectangle) Area() float32 {
	return r.Width * r.Height
}

func main() {
	var s Shape = Circle{Radius: 5}
	println("Circle Area:", s.Area())
	s = Rectangle{Width: 4, Height: 6}
	println("Rectangle Area:", s.Area())
}
