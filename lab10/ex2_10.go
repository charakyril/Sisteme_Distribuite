package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

type Message struct {
	Value float64
	Reply chan Message // nil στην απάντηση (Pull)
}

type Command struct {
	Peer chan Message // ο γείτονας με τον οποίο θα γίνει η ανταλλαγή
}

// node: μόνο η ίδια η goroutine αλλάζει την τιμή της.
func node(x float64, inbox chan Message, cmd <-chan Command,
	done chan<- struct{}, result chan<- float64) {
	for {
		select {
		case c, ok := <-cmd:
			if !ok {
				result <- x
				return
			}
			reply := make(chan Message, 1)
			c.Peer <- Message{Value: x, Reply: reply} // Push
			x = (x + (<-reply).Value) / 2             // Pull
			done <- struct{}{}
		case msg := <-inbox:
			msg.Reply <- Message{Value: x}
			x = (x + msg.Value) / 2
			done <- struct{}{}
		}
	}
}

func fail(text string) {
	fmt.Fprintln(os.Stderr, text)
	os.Exit(1)
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil || n <= 0 || k < 0 {
		fail("μη έγκυρα n, k")
	}
	values := make([]float64, n)
	for i := range values {
		if _, err := fmt.Fscan(in, &values[i]); err != nil {
			fail("μη έγκυρες αρχικές τιμές")
		}
	}

	
	adj := make([][]int, n)
	var m int
	if _, err := fmt.Fscan(in, &m); err == nil {
		for e := 0; e < m; e++ {
			var u, v int
			if _, err := fmt.Fscan(in, &u, &v); err != nil || u < 0 || u >= n || v < 0 || v >= n || u == v {
				fail("μη έγκυρη ακμή")
			}
			adj[u] = append(adj[u], v)
			adj[v] = append(adj[v], u)
		}
	} else {
		for u := 0; u < n; u++ {
			for v := 0; v < n; v++ {
				if u != v {
					adj[u] = append(adj[u], v)
				}
			}
		}
	}

	var active []int // κόμβοι με τουλάχιστον έναν γείτονα
	for i := range adj {
		if len(adj[i]) > 0 {
			active = append(active, i)
		}
	}

	inboxes := make([]chan Message, n)
	cmds := make([]chan Command, n)
	results := make([]chan float64, n)
	done := make(chan struct{}, 2)
	for i := 0; i < n; i++ {
		inboxes[i] = make(chan Message)
		cmds[i] = make(chan Command)
		results[i] = make(chan float64, 1)
		go node(values[i], inboxes[i], cmds[i], done, results[i])
	}

	for t := 0; t < k && len(active) > 0; t++ {
		i := active[rand.Intn(len(active))]
		j := adj[i][rand.Intn(len(adj[i]))]
		cmds[i] <- Command{Peer: inboxes[j]}
		<-done // περιμένουμε και τους δύο κόμβους
		<-done
	}

	out := make([]string, n)
	for i := 0; i < n; i++ {
		close(cmds[i])
		out[i] = fmt.Sprintf("%.4f", <-results[i])
	}

	fmt.Println(strings.Join(out, " "))
}
