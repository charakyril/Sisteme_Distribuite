package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	NOOP = 0
	INS = 1
	DEL = 2
)

type Op struct {
	kind int
	pos  int
	ch   rune
	id   int
}

// IT(a, b): προσαρμόζει την a ώστε να εφαρμοστεί μετά την b
func IT(a, b Op) Op {
	if a.kind == NOOP || b.kind == NOOP {
		return a
	}
	if a.kind == INS {
		if b.kind == INS {
			if b.pos < a.pos || (b.pos == a.pos && b.id < a.id) {
				a.pos++
			}
		} else if b.pos < a.pos { // b = del
			a.pos--
		}
	} else { // a = del
		if b.kind == INS {
			if b.pos <= a.pos {
				a.pos++
			}
		} else { // b = del
			if b.pos < a.pos {
				a.pos--
			} else if b.pos == a.pos {
				a.kind = NOOP
			}
		}
	}
	return a
}

func apply(doc []rune, o Op) []rune {
	switch o.kind {
	case INS:
		doc = append(doc, 0)
		copy(doc[o.pos+1:], doc[o.pos:])
		doc[o.pos] = o.ch
	case DEL:
		doc = append(doc[:o.pos], doc[o.pos+1:]...)
	}
	return doc
}

type Client struct {
	id     int
	doc    []rune
	buffer []Op
	inbox  chan Op
}

// operație locală
func (c *Client) local(o Op) {
	c.doc = apply(c.doc, o)
	c.buffer = append(c.buffer, o)
}

// pasul 3: recepție de la server
func (c *Client) receive(s Op) {
	newBuf := []Op{}
	for _, l := range c.buffer {
		newBuf = append(newBuf, IT(l, s)) // L adaptată la S
		s = IT(s, l)                      // S adaptată la L
	}
	c.buffer = newBuf
	c.doc = apply(c.doc, s)
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var n, m int
	fmt.Fscan(reader, &n, &m)

	clients := make([]*Client, n)
	for i := range clients {
		clients[i] = &Client{id: i, inbox: make(chan Op, 100)}
	}
	toServer := make(chan Op, 100)
	var serverDoc []rune

	// trimite o operație prin server și o livrează celorlalți
	deliver := func(from int, o Op) {
		toServer <- o
		got := <-toServer // serverul primește
		serverDoc = apply(serverDoc, got)
		for _, c := range clients {
			if c.id != from {
				c.inbox <- got
			}
		}
		for _, c := range clients {
			if c.id != from {
				c.receive(<-c.inbox)
			}
		}
	}

	for i := 0; i < m; i++ {
		var cmd string
		fmt.Fscan(reader, &cmd)
		switch cmd {
		case "INS":
			var id, pos int
			var s string
			fmt.Fscan(reader, &id, &pos, &s)
			clients[id].local(Op{INS, pos, []rune(s)[0], id})
		case "DEL":
			var id, pos int
			fmt.Fscan(reader, &id, &pos)
			clients[id].local(Op{kind: DEL, pos: pos, id: id})
		case "READ":
			var id int
			fmt.Fscan(reader, &id)
			fmt.Printf("\"%s\"\n", string(clients[id].doc))
		case "SYNC":
			for _, c := range clients {
				for _, o := range c.buffer {
					deliver(c.id, o)
				}
				c.buffer = nil
			}
		}
	}
}
