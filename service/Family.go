package service

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/algo-project/dto"
)

// type Family struct {
// 	Seed    int
// 	Members []int
// 	Hub     int
// }

func StartFamily(Instance dto.Instance, checker *map[int]bool) ([]dto.Family, error) {
	n := Instance.NodeData.NumberOfNodes
	if len(Instance.TQ) != n {
		return nil, fmt.Errorf("(ERROR BRO STOP StartFamily) TQ rows = %d, nodes = %d", len(Instance.TQ), n)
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
	max := 10
	min := 3
	randomNUmber := rand.Intn(min-max+1) + min
	chunkSize := 0

	chunkSize = randomNUmber
	fmt.Print(randomNUmber)
	fmt.Print("\n")
	if chunkSize == 0 {
		return nil, fmt.Errorf("(ERRRROR StartFamily)", n)
	}

	seeds := make([]dto.TQNode, 0, randomNUmber)
	for k := 0; k < len(sorted); k++ {
		if k >= len(sorted){
			size := 
		}
		start := k * chunkSize
		end := start + chunkSize
		if end > n {
			end = n
		}
		if start >= end {
			break
		}
		chunk := sorted[start:end]
		seeds = append(seeds, chunk[len(chunk)/2])
	}

	// reserve every seed first so an earlier family can't steal a later seed
	for _, seed := range seeds {
		(*checker)[seed.ID] = true
	}

	families := make([]dto.Family, 0, len(seeds))
	for _, seed := range seeds {
		fam := dto.Family{
			// seed.TQValue is its global row total (used for sorting), not a family cost
			Members: []dto.TQNode{{ID: seed.ID}},
			Hub:     seed.ID,
		}
		// max := 10
		// min := 3
		// randomNUmber := rand.Intn(max - min + 1)

		for len(fam.Members) <= 3 && len(fam.Members) >= 10 {
			bestJ := -1
			bestCost := math.Inf(1)

			for j := 0; j < n; j++ {
				if (*checker)[j] {
					continue
				}
				c := Instance.TQ[seed.ID][j].TQValue
				if c < bestCost {
					bestCost = c
					bestJ = j
				}
			}
			if bestJ == -1 {
				break
			}
			(*checker)[bestJ] = true
			fam.Members = append(fam.Members, dto.TQNode{ID: bestJ, TQValue: bestCost})
		}

		families = append(families, fam)
	}

	return families, nil
}
