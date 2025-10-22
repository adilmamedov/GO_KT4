package main

import (
	"fmt"
)

func sumSlice(arr []int, c chan int) {
	sum := 0
	for _, v := range arr {
		sum += v
	}
	c <- sum
}

func main() {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	c := make(chan int)

	mid := len(arr) / 2

	go sumSlice(arr[:mid], c)
	go sumSlice(arr[mid:], c)

	sum1 := <-c
	sum2 := <-c

	total := sum1 + sum2
	fmt.Println("Сумма элементов массива:", total)
}
