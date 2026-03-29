package main
import "fmt"
type speaker interface {
	speak() string
}
// animal 1
type dog struct {
	name string 
}
func (d dog) speak() string {
	return "Woof!"
}
//animal 2
type cat struct {
	name string 
}
func (c cat) speak() string {
	return "Meow!"
}

//animal 3
type human struct {
	name string
}
func (h human) speak() string {
	return "yo yo mutherfucker!, this auto completion of github copilot can also write bad words."
}

func makeSound (s speaker){ // --> this makes us to pass any type that implements the speaker interface methods, so we can pass both dog and cat
//  to this function because they both implement the speak method of the speaker interface
	fmt.Println(s.speak())
}

// otherwise we have to do 
// func makeDogSound(d dog){
// 	fmt.Println(d.speak())
// }	
// func makeCatSound(c cat){
// 	fmt.Println(c.speak())
// }

func main(){
	d := dog{name: "Buddy"}
	c := cat{name: "Whiskers"}
	b := human{name: "Brijesh"}
	makeSound(d)
	makeSound(c)
	makeSound(b)
}

// package main
// import "fmt"

// type paymenter interface {
// 	pay(amount float64)
// }

// type razorPay struct{}
// func (r razorPay) pay(amount float64) {
// 	// logic for making razor pay payment
// 	fmt.Printf("Payment of $%.2f made successfully using RazorPay!\n", amount)
// }

// type payPal struct{}
// func (p payPal) pay(amount float64) {
// 	// logic for making paypal payment
// 	fmt.Printf("Payment of $%.2f made successfully using PayPal!\n", amount)
// }


// type payment struct{
// 	gateway paymenter
// }
// func (p payment) makePayment(amount float64) {
// 	// razorPayPaymentGateWay := razorPay{}
// 	// razorPayPaymentGateWay.pay(amount)
// 	// payPalPaymentGateWay := payPal{}
// 	// payPalPaymentGateWay.pay(amount)
// 	// instead of creating separate variables for each payment gateway, we can directly call the pay method of the gateway interface, because both razorPay and payPal implement the paymenter interface, so we can use the gateway variable to call the pay method, and it will call the appropriate pay method based on the type of gateway that is assigned to it
// 	p.gateway.pay(amount)
// }


// func main()  {
// 	newpayment := payment{
// 		gateway: payPal{},
// 	}
// 	newpayment2 := payment{
// 		gateway: razorPay{},
// 	}
// 	newpayment.makePayment(50.25)
// 	newpayment2.makePayment(75.00)
// 	newpayment.makePayment(100.50)
// }