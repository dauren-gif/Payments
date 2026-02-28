package methods

import (
	"fmt"
	"math/rand"
)

type Paypal struct{}

func NewPaypal() Paypal{
	return Paypal{}
}

func (c Paypal) Pay(usd int) int {
	fmt.Println("оплата Paypal")
	fmt.Println("размер оплаты: ", usd, "usd")

	return rand.Int()
}

func (c Paypal) Cancel(id int){
	fmt.Println("отмена Paypal-операции ID: ", id)
}