package shell

import (
	"fmt"
	"os"
	//"strconv"
)

/*
Evaluation:
1- Get string input with this chars "( )" "0 1 2 3 4 5 6 7 8 9 + - * / % ^" //"true false && || == != > < >= <="
2- Tokenize string
3- Parse string into a Syntax Tree
4- Calculate and display result
*/

func evaluation(str string) ()  {
	fmt.Fprintf(os.Stderr, "Evaluating %s\n", str)
}

func checkString(str string) bool {
	return true
}