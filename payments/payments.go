package payments

type PaymentMethod interface{
	Pay(usd int)int
	Cancel(id int)
}
type PaymentModule struct{
	//сохранять инфу об оплатах 
	  
	paymentMethod PaymentMethod
}

func NewPaymentModule(paymentMethod PaymentMethod) *PaymentModule {
	return &PaymentModule{
		paymentMethod: paymentMethod,
	}
}

// Метод Pay()
// Принимает:
// 1 Описание проводимой оплаты
// 2 Сумму оплаты
// Возвращает:
// 1 ID проведённой операции
func(p PaymentModule)Pay(description string, usd int)int{
// 1 Проводим оплату через выбранный метод проведения оплат
	id := p.paymentMethod.Pay(usd)

	info:= PaymentInfo{
		Description: description,
		Usd: usd,
		Cancelled: false,
	}
// 2 В ответ получаем ID проведённой оплаты
// 3 сохраняем инфу от проведенной операции
	//опиние операции 
	//сколько потрачено
	//отмененная ли операция
// 4 возврат id проведенной оплаты
}


// Метод Cancel()
// Принимает:
// - ID операции
// Возвращает:
// - Ничего не возвращает
func(p PaymentModule)Cancel(){}

// Метод Info()
// Принимает:
// - ID операции
// Возвращает:
// - Информацию о проведённой операции
func(p PaymentModule)Info(){}

// Метод AllInfo()
// Принимает:
// - Ничего не принимает
// Возвращает:
// - Информацию о всех проведённых операциях
func(p PaymentModule)AllInfo(){}
