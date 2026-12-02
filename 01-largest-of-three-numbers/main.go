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

// START
// TAKE THREEE VALUES A,B,C
//  SET LARGEST=A
//   IF B > LARGEST
//         SET LARGEST =B
// 	 IF C > LARGEST
// 	   SET LARGEST = c

// 	PRINT  LARGEST
// END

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
