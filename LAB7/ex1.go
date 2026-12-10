package main

import (
	"fmt"
	"math/rand"
)

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	s           int
	n           int
	isByzantine bool
	inbox       chan Message
}

func main() {
	var n, s int
	fmt.Scan(&n, &s)
	var v []int
	for len(v) < n {
		var str string
		fmt.Scan(&str)
		for _, c := range str {
			v = append(v, int(c-'0'))
		}
	}
	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{i, v[i], s, n, false, make(chan Message, 2*n)}
	}
	for cnt := 0; cnt < s; {
		b := rand.Intn(n)
		if !nodes[b].isByzantine {
			nodes[b].isByzantine = true
			cnt++
		}
	}
	for t := 0; t <= s+1; t++ {
		for _, a := range nodes {
			for _, b := range nodes {
				val := a.x
				if a.isByzantine {
					val = rand.Intn(2)
				}
				b.inbox <- Message{a.id, 1, val}
			}
		}
		maj := make([]int, n)
		mult := make([]int, n)
		for _, a := range nodes {
			ones := 0
			for k := 0; k < n; k++ {
				m := <-a.inbox
				ones += m.Value
			}
			if ones >= n/2+1 {
				maj[a.id] = 1
				mult[a.id] = ones
			} else {
				maj[a.id] = 0
				mult[a.id] = n - ones
			}
		}
		king := nodes[t%n]
		for _, b := range nodes {
			val := maj[king.id]
			if king.isByzantine {
				val = rand.Intn(2)
			}
			b.inbox <- Message{king.id, 2, val}
		}
		for _, a := range nodes {
			tie := (<-a.inbox).Value
			if a.isByzantine {
				continue
			}
			if float64(mult[a.id]) > float64(n)/2+float64(s) {
				a.x = maj[a.id]
			} else {
				a.x = tie
			}
		}
	}
	for _, a := range nodes {
		if !a.isByzantine {
			fmt.Println(a.x)
			break
		}
	}
}
