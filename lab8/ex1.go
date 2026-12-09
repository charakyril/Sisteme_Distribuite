package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	READ = iota
	WRITE
	UPDATE
	STOP
)

type Message struct {
	Type int
	Val  int
}

func main() {
	rd := bufio.NewReader(os.Stdin)
	wr := bufio.NewWriter(os.Stdout)
	defer wr.Flush()

	var n, m int
	fmt.Fscan(rd, &n, &m)

	in := make([]chan Message, n)
	for i := range in {
		in[i] = make(chan Message, n+2)
	}
	ack := make(chan bool, n) // ACK-uri προς τον κόμβο 0
	resp := make(chan int, 1) // απαντήσεις προς τον πελάτη

	for i := 0; i < n; i++ {
		go func(id int) {
			x := 0
			for msg := range in[id] {
				switch msg.Type {
				case READ: // R1, R2
					resp <- x
				case WRITE:
					if id != 0 { // W2: προώθηση στον κύριο
						in[0] <- msg
						continue
					}
					x = msg.Val // W3: ενημέρωση τοπικά
					for j := 1; j < n; j++ {
						in[j] <- Message{UPDATE, x}
					}
					for j := 1; j < n; j++ { // W4: αναμονή όλων των ACK
						<-ack
					}
					resp <- 0 // W5: ολοκλήρωση
				case UPDATE: // backup
					x = msg.Val
					ack <- true
				case STOP:
					return
				}
			}
		}(i)
	}

	for k := 0; k < m; k++ {
		var op string
		var id int
		fmt.Fscan(rd, &op, &id)
		if op == "R" {
			in[id] <- Message{Type: READ}
			fmt.Fprintln(wr, <-resp)
		} else {
			var val int
			fmt.Fscan(rd, &val)
			in[id] <- Message{WRITE, val} // W1
			<-resp                        // blocking: περιμένουμε W5
		}
	}
	for i := 0; i < n; i++ {
		in[i] <- Message{Type: STOP}
	}
}
