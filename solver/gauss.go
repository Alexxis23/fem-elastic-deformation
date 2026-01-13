package solver

import (
	"math"
)

func getGaussLegendre2Points() []QuadraturePoint {
	val := 1.0 / math.Sqrt(3.0)
	return []QuadraturePoint{
		{-val, 1.0},
		{val, 1.0},
	}
}

func GaussElimination(A Matrix, b Vector) []float64 {
	n := len(b)
	M := make([][]float64, n)

	for i := range A {
		M[i] = make([]float64, n)
		copy(M[i], A[i])
	}
	x := make([]float64, n)
	copy(x, b)

	for k := 0; k < n; k++ {
		maxRow := k
		for i := k + 1; i < n; i++ {
			if math.Abs(M[i][k]) > math.Abs(M[maxRow][k]) {
				maxRow = i
			}
		}
		M[k], M[maxRow] = M[maxRow], M[k]
		x[k], x[maxRow] = x[maxRow], x[k]

		for i := k + 1; i < n; i++ {
			factor := M[i][k] / M[k][k]
			x[i] -= factor * x[k]
			for j := k; j < n; j++ {
				M[i][j] -= factor * M[k][j]
			}
		}
	}

	sol := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := 0.0
		for j := i + 1; j < n; j++ {
			sum += M[i][j] * sol[j]
		}
		sol[i] = (x[i] - sum) / M[i][i]
	}

	return sol
}

func Integrate(integral Integral) float64 {
	quadPoints := getGaussLegendre2Points()
	h := integral.End - integral.Start
	detJ := h / 2.0 // Jakobian transformacji
	integralValue := 0.0

	for _, q := range quadPoints {
		// Mapowanie współrzędnej lokalnej xi [-1, 1] na globalną x
		xGlobal := (h/2.0)*q.Xi + (integral.Start+integral.End)/2.0

		// Suma ważona: waga * wartość funkcji * jakobian
		integralValue += q.Weight * integral.F(xGlobal) * detJ
	}

	return integralValue
}
