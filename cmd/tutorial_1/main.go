package main
import ("fmt"
"errors" )
func main(){
 var PrintValue string = "Hello World"
 printMe(PrintValue)

 var numerator int =10
 var denominator int =0
 var result , remainder ,err = intDivision(numerator, denominator)
 switch {
 case err!=nil:
	fmt.Printf(err.Error())
 case remainder == 0:
	fmt.Printf("the result of the integer division is %v", result)
 default:
	fmt.Printf("the result if tge interger div is %v with the remainder %v", result, remainder)
 }
 
}

func printMe(PrintValue string){
	fmt.Println(PrintValue)
}

func intDivision(numerator int, denominator int, ) (int,int,error) {
	var err error
	if denominator == 0{
		err = errors.New("denominator cannot be 0")
		return 0,0, err
	}
	var result int = numerator/denominator
	var remainder int = numerator%denominator
	return result, remainder , err
}