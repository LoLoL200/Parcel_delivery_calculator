package main

import (
	"fmt"
	"math"
	"time"
)

// //  Base tariff
var standardRate float64 = 1.5
var expressRate float64 = 2.5

// // Cost packing materials by м²
var m2 float64 = 10000
var standardPackagingRate float64 = 40.0
var reinforcedPackagingRate float64 = 50.0
var premiumPackagingRate float64 = 75.0

// Input
func getNumberInput(prompt string) float64 {
	var input float64
	fmt.Print(prompt)
	fmt.Scanln(&input)
	return input
}

// YES/NO
func getYesNoInput(prompt string) bool {
	var response string
	fmt.Print(prompt)
	fmt.Scanln(&response)
	if response == "так" || response == "Так" || response == "ТАК" {
		return true
	}
	return false
}

// / 4 Exit
func exit() {
	if getYesNoInput("Бажаєте повернутися до головного меню? (так/ні): ") {
		entry()
	} else {
		fmt.Println("Дякуємо за використання!")
	}

}

// / 3 Calculation of packaging materials

// Calculates the amount of packaging material
func calculatePackagingMaterial(length, width, height float64, packagingType int) float64 {
	switch packagingType {
	case 1:
		squarePacung := 2 * (length + width + height) / 10000 * standardPackagingRate
		return squarePacung
	case 2:
		squarePacung := 2 * (length + width + height) / 10000 * reinforcedPackagingRate
		return squarePacung
	case 3:
		squarePacung := 2 * (length + width + height) / 10000 * premiumPackagingRate
		return squarePacung
	default:
		fmt.Println("<<<<<<Помилка ви водите невірні данні, тому спробусте ще раз!>>>>>>")

	}
	return 0
}

// Calculates the cost of packaging materials
func calculatePackagingCost(materialAmount float64, materialType int) float64 {
	switch materialType {
	case 1:
		materal := materialAmount * standardPackagingRate
		return materal
	case 2:
		materal := materialAmount * reinforcedPackagingRate
		return materal
	case 3:
		materal := materialAmount * premiumPackagingRate
		return materal
	default:
		fmt.Println("<<<<<<Помилка ви водите невірні данні, тому спробусте ще раз!>>>>>>")

	}
	return 0
}

func packagingMaterials() {

	//
	fmt.Println("--- Розрахунок пакувальних матеріалів ---")
	length := getNumberInput("Введіть довжину посилки (см): ")
	width := getNumberInput("Введіть ширину посилки (см): ")
	height := getNumberInput("Введіть висоту посилки (см): ")

	//
	fmt.Println("Виберіть тип пакувального матеріалу:")
	fmt.Printf("1. Стандартний картон\n2. Посилений картон з плівкою\n3. Преміум пакування\n")
	packagingTape := getNumberInput("> ")
	packagingMaterial := calculatePackagingMaterial(length, width, height, int(packagingTape))

	//
	fmt.Println("Результати розрахунку пакувальних матеріалів:")
	fmt.Printf("Необхідна кількість пакувального матеріалу:  %.2f m2 \n", packagingMaterial)
	material := calculatePackagingCost(packagingMaterial, int(packagingTape))
	fmt.Printf("Вартість пакувальних матеріалів: %.2f грн\n", material)
}

// / 2 Estimated delivery time

// Calculates the base delivery time
func calculateBaseDeliveryTime(distance float64, deliveryType int) float64 {
	switch deliveryType {
	case 1:
		baseTime := distance / 125
		return baseTime
	case 2:
		baseTime := distance / 125 / 2
		return baseTime
	default:
		fmt.Println("<<<<<<Помилка ви водите невірні данні, тому спробусте ще раз!>>>>>>")

	}
	return 0
}

// Adds delay time due to weather conditions
func addWeatherDelay(baseTime float64, weatherCondition int) float64 {
	switch weatherCondition {
	case 1:
		weatherTime := baseTime / 2
		return weatherTime
	case 2:
		weatherTime := baseTime * 0.5
		return weatherTime
	case 3:
		weatherTime := baseTime * 2
		return weatherTime
	default:
		fmt.Println("<<<<<<Помилка ви водите невірні данні, тому спробусте ще раз!>>>>>>")

	}
	return 0
}

// Determines the final delivery time with all delays
func calculateFinalDeliveryTime(baseTime, weatherDelay float64, isWeekend bool) float64 {
	finalTime := weatherDelay + baseTime
	if isWeekend {
		finalTime += 1
	} else {
		fmt.Println("<<<<<<Помилка ви водите невірні данні, тому спробусте ще раз!>>>>>>")
	}
	return finalTime
}

func timeDelivery() {
	// Getting the current date
	currentDate := time.Now()

	fmt.Println("--- Оцінка часу доставки ---")
	distance := getNumberInput("Введіть відстань доставки (км):")

	// Type delivery
	fmt.Println("Виберіть тип доставки:")
	fmt.Printf("1. Стандартна\n2. Експрес\n")
	deliveryType := getNumberInput("> ")

	// Weather conditions
	fmt.Println("Виберіть погодні умови:")
	fmt.Printf("1. Хороші\n2. Задовільні\n3. Погані\n")
	weatherCondition := getNumberInput("> ")

	// Weekend
	var weekend string
	fmt.Printf("Сьогодні вихідний день? (так/ні):")
	fmt.Scanln(&weekend)
	isWeekend := weekend == "так"

	baseDeliveryTime := calculateBaseDeliveryTime(distance, int(deliveryType))
	weatherDelay := addWeatherDelay(baseDeliveryTime, int(weatherCondition))
	finalDeliveryTime := calculateFinalDeliveryTime(baseDeliveryTime, weatherDelay, isWeekend)

	// Delivery date calculation
	deliveryDays := int(finalDeliveryTime)

	// Adding days to a date
	deliveryDate := currentDate.AddDate(0, 0, int(deliveryDays))

	// Output of results
	fmt.Println("\n--- Результат ---")
	fmt.Printf("Базовий час доставки: %.2f дні\n", baseDeliveryTime)
	fmt.Printf("Час з урахуванням погоди: %.2f дні\n", weatherDelay)
	if isWeekend {
		fmt.Println("Вихідний день: так (+1 день затримки)")
	} else {
		fmt.Println("Вихідний день: ні")
	}
	fmt.Printf("Остаточний час доставки: %.2f дні\n", finalDeliveryTime)
	fmt.Printf("Очікувана дата доставки: %s\n", deliveryDate.Format("02-01-2006"))

}

// / 1 Shipping cost calculation

// Calculates a base cost based on weight and distance
func calculateBasePrice(weight, distance float64) float64 {

	basePrice := weight / m2 * distance / standardRate
	roundedValue := math.Round(basePrice*100) / 100
	return roundedValue
}

// Calculates additional cost for delivery type
func calculateDeliveryTypePrice(basePrice float64, deliveryType int) float64 {
	switch deliveryType {
	case 1:
		standartPrice := basePrice / standardRate
		return standartPrice
	case 2:
		expressPrice := basePrice / expressRate * 2
		return expressPrice
	default:
		fmt.Println("<<<<<<Помилка ви водите невірні данні, тому спробусте ще раз!>>>>>>")

	}
	return 0
}

// Calculates discount based on customer status
func calculateDiscount(basePrice float64, clientStatus int) float64 {
	switch clientStatus {
	case 1:
		clientNew := basePrice / 100 * 20
		return clientNew
	case 2:
		clientOld := basePrice / 100 * 30
		return clientOld
	default:
		fmt.Println("<<<<<<Помилка ви водите невірні данні, тому спробусте ще раз!>>>>>>")

	}

	return basePrice
}

// Determines the final delivery cost
func calculateFinalPrice(basePrice, additionalPrice, discount float64) float64 {
	summ := basePrice + additionalPrice - discount
	return summ
}
func shipping() {
	weight := getNumberInput("Введіть вагу посилки (кг): ")
	length := getNumberInput("Введіть довжину посилки (см): ")
	width := getNumberInput("Введіть ширину посилки (см): ")
	height := getNumberInput("Введіть висоту посилки (см): ")

	fmt.Println("Виберіть тип доставки:")
	fmt.Println("1. Стандартна")
	fmt.Println("2. Експрес")
	deliveryType := getNumberInput("> ")

	distance := getNumberInput("Введіть відстань доставки (км): ")

	fmt.Println("Виберіть статус клієнта:")
	fmt.Println("1. Звичайний")
	fmt.Println("2. Постійний")
	clientStatus := getNumberInput("> ")

	// Calculation
	fmt.Println("\nРезультати розрахунку вартості:")
	volume := width * length * height
	weightc := volume * weight

	basePrice := calculateBasePrice(weightc, distance)
	fmt.Printf("Базова вартість: %2.f грн\n", basePrice)

	deliveryPrice := calculateDeliveryTypePrice(basePrice, int(deliveryType))
	fmt.Printf("Додаткова вартість (Експрес): %2.f грн\n", deliveryPrice)

	discount := calculateDiscount(basePrice, int(clientStatus))
	fmt.Printf("Знижка: %2.f грн\n", discount)

	total := calculateFinalPrice(basePrice, deliveryPrice, discount)
	fmt.Printf("Загальна вартість: %2.f грн\n", total)

}

func entry() {
	fmt.Println("=== Калькулятор доставки посилок ===")
	fmt.Println("1. Розрахунок вартості доставки")
	fmt.Println("2. Оцінка часу доставки")
	fmt.Println("3. Розрахунок пакувальних матеріалів")
	fmt.Println("4. Вихід")
	var choise int
	fmt.Printf("> ")
	fmt.Scanln(&choise)
	switch choise {

	// Case shipping cost calculation
	case 1:
		shipping()
		var prompt string
		fmt.Printf("Бажаєте повернутися до головного меню? (так/ні):")
		fmt.Scanln(&prompt)
		getYesNoInput(prompt)

	// Case shipping cost calculation
	case 2:
		timeDelivery()

	// Case shipping cost calculation
	case 3:
		packagingMaterials()

	// Case shipping cost calculation
	case 4:
		exit()

	// Case other values
	default:
		fmt.Println("<<<<<<Будьласка вводіть числа від 1 до 4, тому спробусте ще раз!>>>>>>")
		if getYesNoInput("Бажаєте заново спробувати? (так/ні): ") {
			entry()
		} else {
			fmt.Println("Дякуємо за використання!")
		}

	}
}

// / Start programm
func main() {
	entry()

}
