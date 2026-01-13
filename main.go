package main

import (
	fem "femelasticdeformation/solver"
	"femelasticdeformation/visualizer"
)

func main() {
	n := 5000

	x, y := fem.Solve(n)

	visualizer.Visualize(x, y, "solution.png")
}
