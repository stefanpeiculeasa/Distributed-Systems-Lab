package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
}

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0
	for src := 0; src < n; src++ {
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}
		for _, d := range dist {
			if d == -1 {
				return -1
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

func ints(line string) []int {
	var r []int
	for _, f := range strings.Fields(line) {
		x, _ := strconv.Atoi(f)
		r = append(r, x)
	}
	return r
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Scan()
	first := ints(sc.Text())
	n, s := first[0], first[1]
	sc.Scan()
	v := ints(sc.Text())
	adj := make([][]int, n)
	nodes := make([]Node, n)
	for i := 0; i < n; i++ {
		sc.Scan()
		adj[i] = ints(sc.Text())
		nodes[i] = Node{i, adj[i], Memory{Info{i, v[i]}: {}}}
	}
	d := diametru(adj)
	fmt.Println("Diametru:", d)
	if d == -1 {
		return
	}
	crashed := make([]bool, n)
	crashes := 0
	t := 0
	for {
		if crashes < s && rand.Intn(2) == 0 {
			c := rand.Intn(n)
			if !crashed[c] {
				crashed[c] = true
				crashes++
			}
		}
		recv := make([][]Info, n)
		for i := 0; i < n; i++ {
			if crashed[i] {
				continue
			}
			for _, j := range nodes[i].Neighbors {
				for info := range nodes[i].M {
					recv[j] = append(recv[j], info)
				}
			}
		}
		for i := 0; i < n; i++ {
			if crashed[i] {
				continue
			}
			for _, info := range recv[i] {
				nodes[i].M[info] = struct{}{}
			}
		}
		if t > (s+1)*d {
			break
		}
		t++
	}
	fmt.Println("Iteratia:", t)
	for i := 0; i < n; i++ {
		if !crashed[i] {
			var list []Info
			for info := range nodes[i].M {
				list = append(list, info)
			}
			sort.Slice(list, func(a, b int) bool { return list[a].ID < list[b].ID })
			for _, info := range list {
				fmt.Printf("(%d, %d) ", info.ID, info.Value)
			}
			fmt.Println()
			break
		}
	}
}
