package service

import (
	"fmt"
	"log"
	"math"

	"github.com/algo-project/dto"
)

// calc the Distance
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

// calc the Quantity
func Quantity(NodesPath []dto.NodePath, NodeGeneralData dto.NodeGeneralData) ([][]float64, error) {
	n := len(NodesPath) / NodeGeneralData.NumberOfNodes

	Q := make([][]float64, n)
	for i := range Q {
		Q[i] = make([]float64, n)
	}

	for _, node := range NodesPath {
		Q[node.FromNode][node.ToNode] = float64(node.Quantity)
	}

	return Q, nil
}

// calc the TQ in a
func TQMatrice(Instance dto.Instance) ([][]dto.TQNode, error) {
	n := len(Instance.Q)
	tq := make([][]dto.TQNode, n)

	for i := 0; i < n; i++ {
		if len(Instance.Q[i]) != n || len(Instance.T[i]) != n {
			return nil, fmt.Errorf("non-square matrix at row %d", i)
		}
		TQrow := make([]dto.TQNode, n)
		for j := 0; j < n; j++ {
			flow := float64(Instance.Q[i][j] + Instance.Q[j][i])
			TQrow[j] = dto.TQNode{
				ID:      j,
				TQValue: Instance.T[i][j] * flow,
			}
		}
		tq[i] = TQrow
	}

	return tq, nil
}

// Sorting
func VeryFast(arr []dto.TQNode) []dto.TQNode {
	// just a check cuz i can
	if len(arr) <= 1 {
		log.Fatal("check you arr size")
		return []dto.TQNode{}
	}

	//vars
	index := len(arr) / 2
	centerId := arr[index].ID
	centerValue := arr[index].TQValue
	tmpTQNode := dto.TQNode{ID: centerId, TQValue: centerValue}
	tmparr := []dto.TQNode{tmpTQNode}
	centerCounter := 0

	for i := 0; i < len(arr); i++ {
		if i == index {
			continue
		}
		if arr[i].TQValue <= centerValue {
			tmparr = append([]dto.TQNode{arr[i]}, tmparr...)
			centerCounter++

		} else {
			tmparr = append(tmparr, arr[i])
		}
	}

	top := VeryFast(tmparr[:centerCounter])
	buttom := VeryFast(tmparr[centerCounter+1:])

	return append(append(top, tmpTQNode), buttom...)

}
