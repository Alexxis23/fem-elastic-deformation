package solver

type QuadraturePoint struct {
	Xi     float64 // Współrzędna w układzie lokalnym [-1, 1]
	Weight float64
}

type Matrix [][]float64
type Vector []float64

type Integral struct {
	Start float64
	End   float64
	F     func(float64) float64
}
