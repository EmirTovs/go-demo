package main

import (
	"fmt"
	"math"
)

func main() {
	const IMTPower = 2
	userHeight := 1.8
	var userKg float64 = 100
	var IMT = userKg / math.Pow(userHeight, IMTPower)
	fmt.Print(IMT)
}