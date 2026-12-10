package main

import (
	"fmt"
	"math/rand"
)

type Message struct {
	From int
}

func main() {
	var n, m, s int
	fmt.Scan(&n, &m, &s)
	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}
	inbox := make([]chan Message, n)
	ctl := make([]chan int, n)
	done := make(chan int, n)
	for i := 0; i < n; i++ {
		inbox[i] = make(chan Message, n)
		ctl[i] = make(chan int)
	}
	for i := 0; i < n; i++ {
		go func(i int) {
			infected := i == s
			for c := range ctl[i] {
				if c == 0 {
					if infected && len(adj[i]) > 0 {
						inbox[adj[i][rand.Intn(len(adj[i]))]] <- Message{i}
						done <- 1
					} else {
						done <- 0
					}
				} else {
					for len(inbox[i]) > 0 {
						<-inbox[i]
						infected = true
					}
					if infected {
						done <- 1
					} else {
						done <- 0
					}
				}
			}
		}(i)
	}
	rounds, msgs, count := 0, 0, 1
	for count < n {
		rounds++
		for i := 0; i < n; i++ {
			ctl[i] <- 0
		}
		for i := 0; i < n; i++ {
			msgs += <-done
		}
		for i := 0; i < n; i++ {
			ctl[i] <- 1
		}
		count = 0
		for i := 0; i < n; i++ {
			count += <-done
		}
	}
	fmt.Println(rounds)
	fmt.Println(msgs)
}
