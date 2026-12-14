package main

// always import fmt for printing out messages to console
import "fmt"

func main() {
	// const is just basically constants, they are unchangeable
	const PI float64 = 3.14159265358979323846264338327950288419716939937510582097494459230781640628620899862803482534211706798214808651328230664709384460
	// var are variables, these can be changed.
	var name string = "Noelle Autumn"
	var (
		age      = 18
		pronouns = "she/her"
	)

	var isFishTasty bool = true
	var doILikeFish bool = false

	var z int = 50
	changeValue(&z) // good example on how ampersand should be used

	var (
		x = 67
		y = 420
	)
	//to print out the variables with text on them, you must use commas to seperate them, unlike java where you use + and rust where you use placeholders and declare it outside the string.
	// correction: you can also use + to join together variables and sentences
	fmt.Println("Hello my name is "+name+", and I am", age, "and my pronouns are", pronouns+", and here's pi!", PI)
	fmt.Println("Is fish tasty for me?: ", isFishTasty == doILikeFish)
	fmt.Println("x + y is:", x+y, "\nx * y is:", x*y)
	// ampersand is a way to point where the variable is located in the memory, it outputs as the memory location of the variable
	fmt.Println("Memory Location of isFishTasty:", &isFishTasty)
	fmt.Println("I am", z)
	// you can also specify what to only print in a varibale (example given in this pi, printing out what type of data type x is, and so on and so forth)
	fmt.Printf("%.5f \n", PI)
	fmt.Printf("%T \n", x)
	fmt.Printf("%t \n", isFishTasty)
	fmt.Printf("%d \n", y)
	// you may also print out the binary of a variable using fmt.Printf()
	fmt.Printf("%b \n", z)
	fmt.Printf("%b \n", 694206767)
	fmt.Printf("%x \n", 694206767)
	// you can also convert to hexadecimal!
	fmt.Printf("%x \n", "Hello my name is Noelle, from the hit game Deltarune, I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. I am Noelle Deltarune. ")
	fmt.Printf("%e \n", PI)

	//for loops are pretty similar to c++ and java, with a minor difference that instead of =, you use :=
	for i := 1; i < 51; i++ {
		fmt.Println("I am Noelle Deltarune.")
		for j := 1; j < 68; j++ {
			fmt.Println(67)
		}
	}
	// if else and switch case are literally, just c++ and java, declare it like this
	var ageif int32 = 21
	if ageif > 18 {
		fmt.Println("You are a legal adult!")
	} else {
		fmt.Println("Sorry, you are not a legal adult! :(")
	}

	switch ageif {
	case 16:
		fmt.Println("Not old enough to visit this site!")
	case 17:
		fmt.Println("Not old enough to visit this site!")
	case 18:
		fmt.Println("Welcome!")
	default:
		if ageif > 18 {
			fmt.Println("Welcome")
		} else {
			fmt.Println("Not old enough to visit this site!")
		}
	}
	// example of array usage
	var array_test = [10]int{5, 10, 15, 20, 25, 30, 35, 40, 45, 50}
	for i := 0; i < len(array_test); i++ {
		fmt.Println(array_test[i])
	}
	// this one counts up to 10, but this can be changed to any number
	var array_counting [50]int
	for i := 0; i < 50; i++ {
		array_counting[i] = i + 1
		fmt.Println(array_counting[i])
	}

	// now to slice an array, you must use another variable for that, and declare the array in the new variable with [<how much you wanna slice>:<the size of the array>]
	// this can be done by doing this
	sliced_array_test := array_test[6:10]
	fmt.Println(sliced_array_test)

	// now for maps you can either make a hardcoded map or a map you can add something into
	var mapping = make(map[string]string) // this is not hardcoded, you need to input values to this map
	mapping["game"] = "CS:GO"             //this is how you input values to a non hardcoded map, but this is still pretty much hardcoded since this is already pre-defined in the code
	mapping["hours_played"] = "6000"
	mapping["started_playing"] = "2020"

	fmt.Printf("mapping\t%v\n", mapping)

	var mapping2 = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5} // now this one is fully hardcoded, asyou can see, you already declared and inserted the map values in the variable itself
	fmt.Printf("mapping2\t%v\n", mapping2)

	// you can also add an empty map for use later
	var mapping3 = make(map[string]string)
	fmt.Println(mapping3 == nil)

	// user inputs is as easy as it follows, it also just uses the fmt module
	var user_input string

	fmt.Print("Enter anything: ")
	fmt.Scan(&user_input)
	fmt.Println("Your input: " + user_input)

}

// must have (<variablename> *<datatype>) for you to be able to change values
func changeValue(z *int) {
	*z = 100
}
