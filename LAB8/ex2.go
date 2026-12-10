package main

import "fmt"

type Message struct {
	Type  string
	Val   int
	Reply chan int
}

var nodes []chan Message
var primary = 0

func node(id int) {
	x := 0
	for m := range nodes[id] {
		switch m.Type {
		case "R":
			m.Reply <- x
		case "W":
			if id != primary {
				r := make(chan int)
				nodes[primary] <- Message{"T", 0, r}
				x = <-r
				primary = id
			}
			x = m.Val
			m.Reply <- 0
		case "T":
			m.Reply <- x
		case "SYNC":
			ack := make(chan int, len(nodes))
			for j := 0; j < len(nodes); j++ {
				if j != id {
					nodes[j] <- Message{"U", x, ack}
				}
			}
			for j := 0; j < len(nodes)-1; j++ {
				<-ack
			}
			m.Reply <- 0
		case "U":
			x = m.Val
			m.Reply <- 0
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)
	nodes = make([]chan Message, n)
	for i := 0; i < n; i++ {
		nodes[i] = make(chan Message, 10)
	}
	for i := 0; i < n; i++ {
		go node(i)
	}
	for k := 0; k < m; k++ {
		var op string
		var id, val int
		fmt.Scan(&op)
		r := make(chan int)
		if op == "SYNC" {
			nodes[primary] <- Message{"SYNC", 0, r}
			<-r
			continue
		}
		fmt.Scan(&id)
		if op == "R" {
			nodes[id] <- Message{"R", 0, r}
			fmt.Println(<-r)
		} else {
			fmt.Scan(&val)
			nodes[id] <- Message{"W", val, r}
			<-r
		}
	}
}
