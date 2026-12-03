package main

import "fmt"

// START

// INPUT A, B, C

// IF A < B AND A < C
//     PRINT A

// ELSE IF B < A AND B < C
//     PRINT B

// ELSE
//     PRINT C

// END
//==========================================================================
// START

// INPUT A, B, C

// SMALLEST = A

// IF B < SMALLEST
//     SMALLEST = B

// IF C < SMALLEST
//     SMALLEST = C

// PRINT SMALLEST

// END


// Time Complexity – O(1):

// "The time complexity is O(1) because I perform only two comparisons, and the number of operations remains constant."

// Auxiliary Space Complexity – O(1):

// "The auxiliary space complexity is O(1) because I use only a fixed number of variables and no extra data structures."

func main() {

	var a, b, c int = 10, 5, 1

	smallest := a

	if b < smallest {
		smallest = b
	}

	if c < smallest {
		smallest = c
	}

	fmt.Print("Smallest : ", smallest)
}
