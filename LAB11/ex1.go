package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var m, n, e, T int
	fmt.Fscan(in, &m, &n, &e, &T)

	a := make([][]float64, m)
	b := make([]float64, m)
	for i := 0; i < m; i++ {
		a[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			fmt.Fscan(in, &a[i][j])
		}
		fmt.Fscan(in, &b[i])
	}

	nb := make([][]int, m)
	// ch[i][j] = canal de la i la j
	ch := make([]map[int]chan []float64, m)
	for i := range ch {
		ch[i] = map[int]chan []float64{}
	}
	for k := 0; k < e; k++ {
		var u, v int
		fmt.Fscan(in, &u, &v)
		nb[u] = append(nb[u], v)
		nb[v] = append(nb[v], u)
		ch[u][v] = make(chan []float64, 1)
		ch[v][u] = make(chan []float64, 1)
	}

	res := make([][]float64, m)
	var wg sync.WaitGroup
	for i := 0; i < m; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			x := make([]float64, n)
			w := map[int]float64{}
			wii := 1.0
			for _, j := range nb[i] {
				d := len(nb[i])
				if len(nb[j]) > d {
					d = len(nb[j])
				}
				w[j] = 1.0 / float64(1+d)
				wii -= w[j]
			}
			norm := 0.0
			for k := 0; k < n; k++ {
				norm += a[i][k] * a[i][k]
			}
			for t := 0; t < T; t++ {
				for _, j := range nb[i] {
					c := make([]float64, n)
					copy(c, x)
					ch[i][j] <- c
				}
				z := make([]float64, n)
				for k := 0; k < n; k++ {
					z[k] = wii * x[k]
				}
				for _, j := range nb[i] {
					xj := <-ch[j][i]
					for k := 0; k < n; k++ {
						z[k] += w[j] * xj[k]
					}
				}
				dot := 0.0
				for k := 0; k < n; k++ {
					dot += a[i][k] * z[k]
				}
				f := (dot - b[i]) / norm
				for k := 0; k < n; k++ {
					z[k] -= f * a[i][k]
				}
				x = z
			}
			res[i] = x
		}(i)
	}
	wg.Wait()

	for i := 0; i < m; i++ {
		for k := 0; k < n; k++ {
			if k > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", res[i][k])
		}
		fmt.Println()
	}
}
