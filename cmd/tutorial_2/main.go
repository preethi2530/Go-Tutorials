package main

import "fmt"

func main(){

	var intArr [3]int32
	intArr[1] = 123
	fmt.Println(intArr[0])
	fmt.Println(intArr[1:2])

	fmt.Println(&intArr[0])
	fmt.Println(&intArr[1])
	fmt.Println(&intArr[2])

	intarr := [3]int32{1,2,3}
	fmt.Println(intarr)

	intslice := []int32{4,5,6}
	intslice = append(intslice, 7)
	fmt.Println(len(intslice), intslice)

	var intslice2 []int32 = []int32{8,9}
	intslice = append(intslice, intslice2...)
	fmt.Println(intslice)

	var intslice3 []int32 = make([]int32,3,8)
	fmt.Printf("length is %v, capacity is %v\n", len(intslice3), cap(intslice3))

	var myMap map[string]uint8 = make(map[string]uint8)
	fmt.Println(myMap)

	var myMap2= map[string]uint8{"Adam":23,"Sarah":45}
	fmt.Println(myMap2["Adam"])
	fmt.Println(myMap2["Jason"])
	var age , ok = myMap2["Jason"]
	if ok{
		fmt.Printf("The age is:%v \n",age)
	}else{
		fmt.Println("Invalid Name")
	}

	for name, age := range myMap2{
		fmt.Printf("Name: %v, Age:%v \n",name, age)
	}

	for i:=0;i<10;i++{
		fmt.Println(i)
	}

}