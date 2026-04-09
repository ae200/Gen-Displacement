package main 



import (
	"fmt"
    "math"
	"bufio"
	"os"
	"strconv"
)

type Motion struct {
	a float64
	v float64
	s float64
	t float64 
}

func GenDisplaceFn(a, v, s float64) func(float64) float64 {
	// This returns an anonymous function (a closure)
	return func(t float64) float64 {
		return 0.5*a*math.Pow(t, 2) + v*t + s
	}
}

func main () {
	// 1. Get initial parameters (simplified for this example)
	
	acceleration := 10.0
	velocity := 2.0
	initialDisplacement := 1.0

	// Create the specific displacement function using our factory
	fn := GenDisplaceFn(acceleration, velocity, initialDisplacement)


	fmt.Println("Enter a float value for time :")
    // Use bufio to handle the entire line of input

	tempScanners := bufio.NewScanner(os.Stdin)
	tempScanners.Scan()
	tempInput := tempScanners.Text()

	// bitSize 64 returns a float64; 32 returns a float64 that fits in a float32
	val, err := strconv.ParseFloat(tempInput, 64)
	if err != nil {
		fmt.Printf("Invalid input, enter the correct value: ")
		return
	}
	// 3. Use the generated function to calculate result
	displacement := fn(val)

	fmt.Printf("After %.2f seconds, the displacement is: %.2f\n", val, displacement)

}