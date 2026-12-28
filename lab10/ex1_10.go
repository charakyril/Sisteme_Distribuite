package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

type Kind int

const (
	Tick   Kind = 0 // αρχή γύρου: όποιος είναι I στέλνει
	Commit Kind = 1 // τέλος γύρου: όποιος έλαβε μήνυμα γίνεται I
	Push   Kind = 2 // μήνυμα μόλυνσης
)

type Message struct {
	Kind Kind
	From int
}

type Report struct {
	Sent     bool
	Infected bool
}

func node(id int, infected bool, neighbors []int, ctrl <-chan Message,
	inboxes []chan Message, reports chan<- Report) {
	for msg := range ctrl {
		switch msg.Kind {
		case Tick:
			sent := false
			if infected && len(neighbors) > 0 {
				j := neighbors[rand.Intn(len(neighbors))]
				inboxes[j] <- Message{Kind: Push, From: id}
				sent = true
			}
			reports <- Report{Sent: sent}
		case Commit:
			// Όλες οι αποστολές του γύρου έχουν ήδη ολοκληρωθεί.
			for len(inboxes[id]) > 0 {
				<-inboxes[id]
				infected = true
			}
			reports <- Report{Infected: infected}
		}
	}
}

// reachable επιστρέφει πόσοι κόμβοι είναι προσβάσιμοι από τον s.
func reachable(adj [][]int, s int) int {
	seen := make([]bool, len(adj))
	seen[s] = true
	queue := []int{s}
	for k := 0; k < len(queue); k++ {
		for _, v := range adj[queue[k]] {
			if !seen[v] {
				seen[v] = true
				queue = append(queue, v)
			}
		}
	}
	return len(queue)
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var n, m, s int
	if _, err := fmt.Fscan(in, &n, &m, &s); err != nil || n <= 0 || m < 0 || s < 0 || s >= n {
		fmt.Fprintln(os.Stderr, "μη έγκυρη είσοδος")
		os.Exit(1)
	}

	adj := make([][]int, n)
	seenEdge := make(map[[2]int]bool)
	for e := 0; e < m; e++ {
		var u, v int
		if _, err := fmt.Fscan(in, &u, &v); err != nil || u < 0 || u >= n || v < 0 || v >= n {
			fmt.Fprintln(os.Stderr, "not valid graph")
			os.Exit(1)
		}
		key := [2]int{min(u, v), max(u, v)}
		if u == v || seenEdge[key] {
			continue
		}
		seenEdge[key] = true
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	if reachable(adj, s) < n {
		fmt.Fprintln(os.Stderr, "the graph is not connected: impossible to achieve full propagation")
		os.Exit(1)
	}

	inboxes := make([]chan Message, n)
	ctrls := make([]chan Message, n)
	reports := make(chan Report, n)
	for i := 0; i < n; i++ {
		// χωρητικότητα n: καμία αποστολή δεν μπλοκάρει
		inboxes[i] = make(chan Message, n)
		ctrls[i] = make(chan Message)
	}
	for i := 0; i < n; i++ {
		go node(i, i == s, adj[i], ctrls[i], inboxes, reports)
	}

	rounds, messages, infected := 0, 0, 1
	for infected < n {
		rounds++

		for _, c := range ctrls {
			c <- Message{Kind: Tick}
		}
		for i := 0; i < n; i++ {
			if r := <-reports; r.Sent {
				messages++
			}
		}

		for _, c := range ctrls {
			c <- Message{Kind: Commit}
		}
		infected = 0
		for i := 0; i < n; i++ {
			if r := <-reports; r.Infected {
				infected++
			}
		}
	}

	for _, c := range ctrls {
		close(c)
	}

	fmt.Println(rounds)
	fmt.Println(messages)
}
