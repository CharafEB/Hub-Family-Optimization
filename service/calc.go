package service

import (
	"math"

	"github.com/algo-project/dto"
)

func Distance(Nodes []dto.Nodes) ([][]float64, error) {
	n := len(Nodes)
	T := make([][]float64, n)
	for i := range T {
		T[i] = make([]float64, n)
	}

	for i := 0; i < len(Nodes); i++ {
		for j := 0; j < len(Nodes); j++ {
			dx := Nodes[i].X - Nodes[j].X
			dy := Nodes[i].Y - Nodes[j].Y
			distance := math.Sqrt(dx*dx + dy*dy)

			T[i][j] = distance
			T[j][i] = distance
		}

	}
	return T, nil
}
