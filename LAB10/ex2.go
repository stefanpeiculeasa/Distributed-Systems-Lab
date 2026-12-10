package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var n, m, k int
	fmt.Scan(&n, &m, &k)
	x := make([]float64, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&x[i])
	}
	e := make([][2]int, m)
	for i := 0; i < m; i++ {
		fmt.Scan(&e[i][0], &e[i][1])
	}
	for t := 0; t < k; t++ {
		ed := e[rand.Intn(m)]
		avg := (x[ed[0]] + x[ed[1]]) / 2
		x[ed[0]] = avg
		x[ed[1]] = avg
	}
	mn, mx := x[0], x[0]
	for _, v := range x {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	if mx-mn < 1e-4 {
		fmt.Printf("Consens: %.4f\n", x[0])
		return
	}
	for _, v := range x {
		fmt.Printf("%.4f ", v)
	}
	fmt.Println()
}
