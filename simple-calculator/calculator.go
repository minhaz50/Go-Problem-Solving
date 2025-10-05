package main

import "fmt"

func calculate (num1, num2 float64, operator string)(float64, error){
	var result float64
	var err error 

	switch operator{
	case "+":
		result = num1 +num2
	case "-":
		result = num1 - num2
	case "*":
		result = num1 * num2
	case "/":
		if num2 == 0{
			err = fmt.Errorf("division by 0 is not allowed")
			return 0, err 
		}
		result = num1 /num2
	default:
		err= fmt.Errorf("invalid Operator")
		return 0, err 
	}
	return result, nil
}

func main() {
	var num1 , num2 float64
	var operator string

	fmt.Println("Enter Your First Number: ")
	fmt.Scanln(&num1)

	fmt.Println("Enter Your Second Number: ")
	fmt.Scanln(&num2)

	fmt.Println("Enter Operator (+,-,*,/)")
	fmt.Scanln(&operator)

	result, err := calculate(num1, num2,operator)

	if err!= nil{
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Result: %.2f\n", result)
}