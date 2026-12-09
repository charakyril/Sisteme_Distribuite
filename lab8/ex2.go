package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var n, m int
	fmt.Fscan(reader, &n, &m)

	vals := make([]int, n) // copy of x in each 
	primary := 0           // main replica 

	for i := 0; i < m; i++ {
		var cmd string
		fmt.Fscan(reader, &cmd)

		switch cmd {
		case "R":
			var id int
			fmt.Fscan(reader, &id)
			fmt.Fprintln(writer, vals[id])

		case "W":
			var id, val int
			fmt.Fscan(reader, &id, &val)
			if id != primary {
				// transfer of object x 
				vals[id] = vals[primary]
				primary = id //new main line 
			}
		
			vals[id] = val

		case "SYNC":
			//// W4: propagation to backups W5: ACK
			for j := 0; j < n; j++ {
				if j != primary {
					vals[j] = vals[primary]
				}
			}
		}
	}
}
