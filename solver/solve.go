package solver

import (
	"fmt"
	"math"
	"time"
)

func E(x float64) float64 {
	if x <= 1.0 {
		return 3.0
	}
	return 5.0
}

func createStiffnessMatrix(x Vector) Matrix {
	n := len(x) - 1
	numNodes := n + 1
	K := make([][]float64, numNodes)
	for i := range K {
		K[i] = make([]float64, numNodes)
	}

	h := x[1] - x[0]

	for i := 0; i < numNodes; i++ {
		for j := 0; j < numNodes; j++ {
			if math.Abs(float64(i-j)) > 1 {
				continue // Poza sąsiednimi węzłami, wartość jest 0
			}

			startIdx := max(max(i, j)-1, 0) // Ograniczmy indeksy do zakresu tablicy
			endIdx := min(min(i, j)+1, n)

			xStart := x[startIdx]
			xEnd := x[endIdx]

			// Oblicz pochodne funkcji bazowych
			ePrim := func(v float64, k int) float64 {
				if v <= x[max(k-1, 0)] || v >= x[min(k+1, n)] {
					return 0
				}
				if v <= x[k] {
					return 1.0 / h
				}
				return -1.0 / h
			}

			// Całka: ∫ E(x) * e'_i(x) * e'_j(x) dx
			K[i][j] += Integrate(Integral{
				Start: xStart,
				End:   xEnd,
				F: func(xx float64) float64 {
					return E(xx) * ePrim(xx, i) * ePrim(xx, j)
				},
			})
		}
	}

	return K
}

func generateNodes(n int, W float64) Vector {
	nodes := make(Vector, n+1)
	h := W / float64(n) // krok siatki
	for i := 0; i <= n; i++ {
		nodes[i] = float64(i) * h
	}
	return nodes
}

func createLoadVector(x Vector) Vector {
	n := len(x)
	F := make([]float64, n) // same 0
	return F
}

func Solve(n int) ([]float64, []float64) {
	start, end := 0.0, 2.0
	W := end - start

	startTime := time.Now()

	defer func() {
		elapsed := time.Since(startTime)
		fmt.Printf("Time elapsed: %s\n", elapsed)
	}()

	println(fmt.Sprintf("Solving for: [%f, %f] with %v values!", start, end, n))

	// KROK 1: Generacja siatki
	x := generateNodes(n, W)

	// KROK 2: Budowa macierzy sztywności
	B := createStiffnessMatrix(x)

	// KROK 3: Budowa wektora obciążeń
	L := createLoadVector(x)

	B[0][0] -= 3.0
	L[0] -= 30.0

	// Zerujemy ostatni wiersz, ustawiamy 1 na przekątnej, 0 w wektorze L
	lastNode := n
	for i := 0; i <= n; i++ {
		B[lastNode][i] = 0.0
	}
	B[lastNode][lastNode] = 1.0
	L[lastNode] = 0.0

	// KROK 4: Rozwiązanie układu
	y := GaussElimination(B, L)

	return x, y
}
