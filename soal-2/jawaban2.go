package main
import "fmt"
func main () {
	var m, n, i, j, c, total, max, min int
	
	fmt.Scan(&m, &n)
	max = -1
	min = -1
	for i = 1; i <= m; i++ {
		total = 0
		for j = 1; j <= n; j++ {
			fmt.Scan(&c)
			total = total + c
		}
		if total > max {
			max = total
			min = i
		}
	}
	fmt.Println(min, max)
}