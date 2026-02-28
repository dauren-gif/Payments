package main

import (
	"gooo/payments"
	"gooo/payments/methods"

	"github.com/k0kubun/pp"
)

func main(){
	method := methods.NewBank()

	paymentModule := payments.NewPaymentModule(method)

	idFood := paymentModule.Pay("burger", 5)
	paymentModule.Pay("iphone 14pro", 500)
	idGame := paymentModule.Pay("fifa2017", 20)

	paymentModule.Cancel(idGame)

	allInfo := paymentModule.AllInfo()
	pp.Println("All payments: ", allInfo)
	FoodInfo := paymentModule.Info(idFood)
	pp.Println("food Info: ", FoodInfo)
}