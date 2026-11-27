package main

import "fmt"

const digits = "9876543210"

var solutions []string

func main() {
	first := int(digits[0] - '0')
	generate(0, "9", 0, first, 1)

	for _, s := range solutions {
		fmt.Println(s)
	}

	fmt.Println("Решений: ", len(solutions))
}

func generate(pos int, expr string, sum, cur, sign int) {
	if pos == len(digits)-1 {
		if sum+sign*cur == 200 {
			solutions = append(solutions, expr+" = 200")
		}
		return
	}
	next := digits[pos+1]
	d := int(next - '0')

	generate(pos+1, expr+string(next), sum, cur*10+d, sign)
	generate(pos+1, expr+"+"+string(next), sum+sign*cur, d, 1)
	generate(pos+1, expr+"-"+string(next), sum+sign*cur, d, -1)
}
