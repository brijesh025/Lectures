package main
import "fmt"
import "time"

type order struct {
	id int 
	name string
	quantity int
	status string
	createdAt time.Time
}
// way to declare methods of the struct
func (o *order) changeStatus(newStatus string) order {
	o.status = newStatus
	return *o
}

func main(){
	// if we don't set the value of a variable then it use it's zero value 
	var order1 order = order {
	id: 1,
	name: "Laptop",
	quantity: 2,
	status: "Processing",
	createdAt: time.Now(),
	}
	fmt.Println(order1)
	order1.changeStatus("Shipped") // ----> will not change value in order1 because changeStatus is using value receiver, it will create a copy of 
	// order1 and change the status in the copy, but not in the original order1
	fmt.Println(order1)

	order2 := order {
	id: 2,
	name: "Smartphone",
	quantity: 5,
	status: "Processing",
	createdAt: time.Now(),
	}
	order2 = order2.changeStatus("Shipped") //-> to change we need to assign the returned value from changeStatus back to order2, because changeStatus 
	// is using value receiver, it will create a copy of order2 and change the status in the copy, but not in the original order2, so we need to 
	// assign the returned value back to order2 to update the original order2
	// better use pass by refrence using pointer receiver to avoid this issue, because with pointer receiver we can change the original value without needing to assign the returned value back to the original variable
	fmt.Println(order2)


	// to directly declare and initialize a struct variable without using the struct name, we can use the following syntax:
	order3 := struct {
		id int
		name string
		quantity int
	}{1, "Tablet", 3}
	fmt.Println(order3)
}