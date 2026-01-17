package main

import (
	"fmt"

	"github.com/0xBlueHatopi/Go_Hackerrank/data_structures/easy"
)

func main() {
	fmt.Println(easy.ReverseArray([]int32{1, 2, 3}))
	fmt.Println(easy.ReverseArray([]int32{1, 2, 3, 4, 5, 6}))
	fmt.Println(easy.ReverseArray([]int32{6, 5, 4, 3, 2, 1}))
	fmt.Println(easy.ReverseArray([]int32{1, 2, 3, 3, 2, 1}))
	fmt.Println(easy.ReverseArray([]int32{1, 9}))
}
