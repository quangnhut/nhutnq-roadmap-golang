package main

import "fmt"

type Person struct {
	Name string
}

func (p Person) Greet() string {
	return "Hi, I'm " + p.Name
}

// Employee embeds Person: Person's fields and methods are "promoted",
// so e.Name and e.Greet() work directly. This is composition, not
// inheritance: an Employee is not a Person and can't be passed where a
// Person is expected.
type Employee struct {
	Person
	Company string
}

// Employee's own Greet shadows the promoted Person.Greet.
func (e Employee) Greet() string {
	return e.Person.Greet() + " and I work at " + e.Company // call the embedded version explicitly
}

func main() {
	p := Person{Name: "Lan"}
	e := Employee{Person: Person{Name: "Nhut"}, Company: "GoShop"}

	fmt.Println(p.Greet())
	fmt.Println(e.Name)           // promoted field
	fmt.Println(e.Greet())        // Employee's own method wins
	fmt.Println(e.Person.Greet()) // the embedded one is still reachable
}
