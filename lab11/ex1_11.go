// Projected Consensus Algorithm (PCA)
package main

import "fmt"

var (
	m, n, e, T int
	neighbors  [][]int
	ch         [][]chan []float64 // ch[i][j]: from node i to node j
)

func node(i int, a []float64, b float64, result chan []float64) {
	x := make([]float64, n) // starts at zero

	for t := 0; t < T; t++ {
		// send x to all neighbors
		for _, j := range neighbors[i] {
			ch[i][j] <- x
		}

		// weighted average: z = x + sum of w_ij * (x_j - x)
		z := append([]float64{}, x...)
		for _, j := range neighbors[i] {
			xj := <-ch[j][i]
			w := 1.0 / float64(1+max(len(neighbors[i]), len(neighbors[j])))
			for k := range z {
				z[k] += w * (xj[k] - x[k])
			}
		}

		// projection onto this node's equation
		diff, norm := -b, 0.0
		for k := range z {
			diff += a[k] * z[k]
			norm += a[k] * a[k]
		}
		for k := range z {
			z[k] -= diff / norm * a[k]
		}
		x = z
	}

	result <- x
}

func main() {
	fmt.Scan(&m, &n, &e, &T)

	// read the equations
	A := make([][]float64, m)
	b := make([]float64, m)
	for i := range A {
		A[i] = make([]float64, n)
		for k := range A[i] {
			fmt.Scan(&A[i][k])
		}
		fmt.Scan(&b[i])
	}

	// read the edges and create the channels
	neighbors = make([][]int, m)
	ch = make([][]chan []float64, m)
	for i := range ch {
		ch[i] = make([]chan []float64, m)
	}
	for range e {
		var u, v int
		fmt.Scan(&u, &v)
		neighbors[u] = append(neighbors[u], v)
		neighbors[v] = append(neighbors[v], u)
		ch[u][v] = make(chan []float64, 1)
		ch[v][u] = make(chan []float64, 1)
	}

	// start the nodes and print their results in order
	results := make([]chan []float64, m)
	for i := range results {
		results[i] = make(chan []float64)
		go node(i, A[i], b[i], results[i])
	}
	for _, r := range results {
		for _, v := range <-r {
			fmt.Printf("%.4f ", v)
		}
		fmt.Println()
	}
}
