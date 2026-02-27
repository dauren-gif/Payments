package payments

type PaymentMethod interface{
	Pay(usd int)int
	Cancel(id int)
}
type PaymentModule struct{
	//сохранять инфу об оплатах 
	paymentsInfo map[int] PaymentInfo //использует копию структуры
	paymentMethod PaymentMethod
}

func NewPaymentModule(paymentMethod PaymentMethod) *PaymentModule {
	return &PaymentModule{
		paymentsInfo: make(map[int]PaymentInfo),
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
// 2 В ответ получаем ID проведённой оплаты
	id := p.paymentMethod.Pay(usd)

	info:= PaymentInfo{
		Description: description,
		Usd: usd,
		Cancelled: false,
	}
// 3 сохраняем инфу от проведенной операции
	//опиние операции 
	//сколько потрачено
	//отмененная ли операция
	p.paymentsInfo[id] = info
// 4 возврат id проведенной оплаты
return id
}


// Метод Cancel()
// Принимает:
// - ID операции
// Возвращает:
// - Ничего не возвращает
func(p PaymentModule)Cancel(id int){
	p.paymentMethod.Cancel(id)

	info, ok := p.paymentsInfo[id]
	if !ok {
		return
	}

	info.Cancelled = true //поменялась копия
	p.paymentsInfo[id] = info //перезаписали и изменили оригинал
}

// Метод Info()
// Принимает:
// - ID операции
// Возвращает:
// - Информацию о проведённой операции
func(p PaymentModule)Info(id int)PaymentInfo {
	info, ok := p.paymentsInfo[id]
	if !ok {
		return PaymentInfo{}
	}
	return info
}

// Метод AllInfo()
// Принимает:
// - Ничего не принимает
// Возвращает:
// - Информацию о всех проведённых операциях
func(p PaymentModule)AllInfo()map[int]PaymentInfo {
	tempMap := make(map[int]PaymentInfo, len(p.paymentsInfo))

	for k, v := range p.paymentsInfo {
		tempMap[k] = v 
	}
	return tempMap //возвращается мапа где указатель направлен на копию данных 
}
