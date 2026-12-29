package service

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/algo-project/dto"
)

func Custemlcoalsearch(Instance dto.Instance, Nodes []dto.Nodes, scales ...int) ([]dto.Family, float64, error) {
	nScales := 30
	if len(scales) > 0 && scales[0] > 0 {
		nScales = scales[0]
	}

	n := Instance.NodeData.NumberOfNodes
	if len(Instance.TQ) != n {
		return nil, 0, fmt.Errorf("(ERROR Custemlcoalsearch) TQ rows = %d, nodes = %d", len(Instance.TQ), n)
	}
	chunkSize := n / 5
	if chunkSize == 0 {
		return nil, 0, fmt.Errorf("(ERROR Custemlcoalsearch) not enaghe nodes: %d", n)
	}

	totalTQ := make([]dto.TQNode, n)
	for i := 0; i < n; i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += Instance.TQ[i][j].TQValue
		}
		totalTQ[i] = dto.TQNode{ID: i, TQValue: sum}
	}
	sorted := VeryFast(totalTQ)

	bestCost := math.Inf(1)
	var bestFamily []dto.Family

	for s := 0; s < nScales; s++ {
		seeds := make([]dto.TQNode, 0, 5)
		for k := 0; k < 5; k++ {
			start := k * chunkSize
			end := start + chunkSize
			if end > n {
				end = n
			}
			if start >= end {
				break
			}
			chunk := sorted[start:end]
			seeds = append(seeds, chunk[rand.Intn(len(chunk))])
		}

		checker := make(map[int]bool, n)
		for _, seed := range seeds {
			checker[seed.ID] = true
		}

		families := make([]dto.Family, 0, len(seeds))
		for _, seed := range seeds {
			fam := dto.Family{
				Members: []dto.TQNode{{ID: seed.ID}},
				Hub:     seed.ID,
			}

			max := 10
			min := 3
			randomNUmber := rand.Intn(max - min + 1)

			for len(fam.Members) < randomNUmber {
				bestJ := -1
				bestJCost := math.Inf(1)
				for j := 0; j < n; j++ {
					if checker[j] {
						continue
					}
					if c := Instance.TQ[seed.ID][j].TQValue; c < bestJCost {
						bestJCost = c
						bestJ = j
					}
				}
				if bestJ == -1 {
					break
				}
				checker[bestJ] = true
				fam.Members = append(fam.Members, dto.TQNode{ID: bestJ, TQValue: bestJCost})
			}
			families = append(families, fam)
		}

		hubs, err := PickHubs(families, Nodes)
		if err != nil {
			return nil, 0, err
		}
		for i := range families {
			families[i].Hub = hubs[i].Node.ID
		}

		families, err = Impact(families, Instance, Nodes)
		if err != nil {
			return nil, 0, err
		}

		if cost := ComputeTotalCost(Instance, Instance.NodeData, families); cost < bestCost {
			bestCost = cost
			bestFamily = families
		}
	}

	return bestFamily, bestCost, nil
}
