// 1 sudo code
// START
// TAKE THREE NUMBERS =A,B,c
//   IF A>B && B>C
//     PRINT A
//   ELSE IF  B>A && B>C
//     PRINT B
//   ELSE
//     PRINT C
// END

//2 sudo code 
// START
// TAKE THREEE VALUES A,B,C
//  SET LARGEST=A
//   IF B > LARGEST
//         SET LARGEST =B
// 	 IF C > LARGEST
// 	   SET LARGEST = c

// 	PRINT  LARGEST
// END


// Time Complexity = O(1)
// Remember: Fixed number of operations = O(1).

// Auxiliary Space = O(1)
// Remember: Fixed amount of extra memory = O(1).

// "The time complexity is O(1) because the code performs a fixed number of comparisons. The auxiliary space complexity is O(1) because it uses a fixed amount of extra memory."

package main

import "fmt"

func main() {
	var a, b, c int = 9, 7, 3
	Largest := a

	if b > Largest {
		Largest = b
	}

	if c > Largest {
		Largest = c
	}
    
	fmt.Print(Largest)
}
