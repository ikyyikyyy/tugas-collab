package main

import "fmt"

func main(){
	var n int
	fmt.Scan(&n)
	
	totalcommit := 0
	streak := 0
	maxstreak := 0
	
	for i := 0; i < n; i++{
		var commit int
		fmt.Scan(&commit)
		
		totalcommit = totalcommit + commit
		
			if commit >= 1 {
				streak = streak + 1
				if streak > maxstreak {
					maxstreak = streak
				}
			}else {
				streak = 0
			}
	}
	fmt.Println(totalcommit, maxstreak)
}