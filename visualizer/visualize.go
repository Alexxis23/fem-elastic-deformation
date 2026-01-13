package visualizer

import (
	"fmt"
	"image/color"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func Visualize(x, y []float64, filename string) error {
	n := len(x) - 1
	return createPlot(x, y, n, filename)
}

func createPlot(x, y []float64, n int, filename string) error {
	p := plot.New()

	p.Title.Text = fmt.Sprintf("Solved FEM for n = %d", n)
	p.X.Label.Text = "x"
	p.Y.Label.Text = "u(x)"

	pts := make(plotter.XYs, len(x))
	for i := range x {
		pts[i].X = x[i]
		pts[i].Y = y[i]
	}

	line, err := plotter.NewLine(pts)
	if err != nil {
		return err
	}
	line.Color = color.RGBA{R: 255, G: 0, B: 0, A: 255}
	line.Width = vg.Points(2)

	p.Add(line)

	if err := p.Save(8*vg.Inch, 6*vg.Inch, filename); err != nil {
		return err
	}

	println("Successfully saved plot!")

	return nil
}
