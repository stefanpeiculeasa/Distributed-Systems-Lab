package main

import "fmt"

type Message struct {
	Type  string
	Val   int
	Reply chan int
}

var nodes []chan Message

func node(id int) {
	x := 0
	for m := range nodes[id] {
		switch m.Type {
		case "R":
			m.Reply <- x
		case "W":
			if id != 0 {
				go func(m Message) {
					r := make(chan int)
					nodes[0] <- Message{"W", m.Val, r}
					<-r
					m.Reply <- 0
				}(m)
			} else {
				x = m.Val
				ack := make(chan int, len(nodes))
				for j := 1; j < len(nodes); j++ {
					nodes[j] <- Message{"U", x, ack}
				}
				for j := 1; j < len(nodes); j++ {
					<-ack
				}
				m.Reply <- 0
			}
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
		fmt.Scan(&op, &id)
		r := make(chan int)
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
