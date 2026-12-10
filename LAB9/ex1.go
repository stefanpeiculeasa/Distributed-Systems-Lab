package main

import "fmt"

type Op struct {
	Type int
	Pos  int
	Ch   rune
	ID   int
}

type Message struct {
	Kind  string
	Op    Op
	Reply chan string
}

var clients []chan Message
var server = make(chan Message, 10)

func IT(a, b Op) Op {
	if a.Type == 0 || b.Type == 0 {
		return a
	}
	if a.Type == 1 && b.Type == 1 {
		if b.Pos < a.Pos || (b.Pos == a.Pos && b.ID < a.ID) {
			a.Pos++
		}
	} else if a.Type == 1 && b.Type == 2 {
		if b.Pos < a.Pos {
			a.Pos--
		}
	} else if a.Type == 2 && b.Type == 1 {
		if b.Pos <= a.Pos {
			a.Pos++
		}
	} else {
		if b.Pos < a.Pos {
			a.Pos--
		} else if b.Pos == a.Pos {
			a.Type = 0
		}
	}
	return a
}

func apply(doc []rune, o Op) []rune {
	if o.Type == 1 {
		r := append([]rune{}, doc[:o.Pos]...)
		r = append(r, o.Ch)
		return append(r, doc[o.Pos:]...)
	}
	if o.Type == 2 {
		r := append([]rune{}, doc[:o.Pos]...)
		return append(r, doc[o.Pos+1:]...)
	}
	return doc
}

func client(id int) {
	var doc []rune
	var buffer []Op
	for m := range clients[id] {
		switch m.Kind {
		case "LOCAL":
			doc = apply(doc, m.Op)
			buffer = append(buffer, m.Op)
		case "SYNC":
			for _, o := range buffer {
				r := make(chan string)
				server <- Message{"OP", o, r}
				<-r
			}
			buffer = nil
		case "REMOTE":
			s := m.Op
			var nb []Op
			for _, l := range buffer {
				nb = append(nb, IT(l, s))
				s = IT(s, l)
			}
			buffer = nb
			doc = apply(doc, s)
		}
		m.Reply <- string(doc)
	}
}

func runServer() {
	var doc []rune
	for m := range server {
		doc = apply(doc, m.Op)
		for c := range clients {
			if c != m.Op.ID {
				r := make(chan string)
				clients[c] <- Message{"REMOTE", m.Op, r}
				<-r
			}
		}
		m.Reply <- ""
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)
	clients = make([]chan Message, n)
	for i := 0; i < n; i++ {
		clients[i] = make(chan Message, 10)
		go client(i)
	}
	go runServer()
	for k := 0; k < m; k++ {
		var cmd string
		var id, pos int
		var ch string
		fmt.Scan(&cmd)
		r := make(chan string)
		switch cmd {
		case "INS":
			fmt.Scan(&id, &pos, &ch)
			clients[id] <- Message{"LOCAL", Op{1, pos, []rune(ch)[0], id}, r}
			<-r
		case "DEL":
			fmt.Scan(&id, &pos)
			clients[id] <- Message{"LOCAL", Op{2, pos, 0, id}, r}
			<-r
		case "READ":
			fmt.Scan(&id)
			clients[id] <- Message{"READ", Op{}, r}
			fmt.Printf("\"%s\"\n", <-r)
		case "SYNC":
			for i := 0; i < n; i++ {
				clients[i] <- Message{"SYNC", Op{}, r}
				<-r
			}
		}
	}
}
