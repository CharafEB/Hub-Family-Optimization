package service

import (
	"fmt"
	"math"

	"github.com/algo-project/dto"
)

// Sorting
func VeryFastAnalysis(arr []dto.Gain) []dto.Gain {
	// just a check cuz i can
	if len(arr) <= 1 {
		return arr
	}

	//vars
	index := len(arr) / 2
	centerValue := arr[index].GapValue
	GapValueNode := arr[index]
	tmparr := []dto.Gain{GapValueNode}
	centerCounter := 0

	for i := 0; i < len(arr); i++ {
		if i == index {
			continue
		}
		if arr[i].GapValue > centerValue {
			tmparr = append([]dto.Gain{arr[i]}, tmparr...)
			centerCounter++

		} else {
			tmparr = append(tmparr, arr[i])
		}
	}

	top := VeryFastAnalysis(tmparr[:centerCounter])
	buttom := VeryFastAnalysis(tmparr[centerCounter+1:])

	return append(append(top, GapValueNode), buttom...)

}

func findIndex(fam dto.Family, nodeID int) int {
	for idx, m := range fam.Members {
		if m.ID == nodeID {
			return idx
		}
	}
	return -1
}

// Select returns the partner j in BestFamily that minimizes the swap delta for moving node i; -1 if no swap improves cost.
func Select(Family []dto.Family, CurrentFamily int, BestFamily int, Instance dto.Instance, i int, gap float64) (int, float64) {
	bestJ := -1
	bestDelta := 0.0

	for _, jNode := range Family[BestFamily].Members {
		j := jNode.ID

		costBest := 0.0
		for _, m := range Family[BestFamily].Members {
			costBest += Instance.TQ[j][m.ID].TQValue
		}

		costCurrent := 0.0
		for _, m := range Family[CurrentFamily].Members {
			costCurrent += Instance.TQ[j][m.ID].TQValue
		}

		gainJ := costBest - costCurrent
		// half of the total within-family cost change from swapping i and j
		delta := -gap - gainJ - 2*Instance.TQ[i][j].TQValue

		if delta < bestDelta {
			bestDelta = delta
			bestJ = j
		}
	}

	return bestJ, bestDelta
}

// swap
func swap(Family []dto.Family, CurrentFamily int, BestFamily int, Instance dto.Instance, Iindex, Jindex int) []dto.Family {
	// jst swap betwwen htem and make sure that u update the famly in the memero not a copy one so hte rest will be set it and also amke sure idnex[0] < 0 so we can tell that we ar in the lcoal optimal
	tempIndexValue := Family[CurrentFamily].Members[Iindex]
	Family[CurrentFamily].Members[Iindex] = Family[BestFamily].Members[Jindex]
	Family[BestFamily].Members[Jindex] = tempIndexValue

	return Family
}
func AnalysisBored(Family []dto.Family, Instance dto.Instance) ([]dto.Gain, error) {
	GainList := []dto.Gain{}

	for famIndex, fam := range Family {
		//{[{8 88603.6690429186} {23 616.187047779233} {20 1228.4531920804736} {4 1346.3059087496658} {21 1663.7533389274513}] 8}
		for _, subfam := range fam.Members {
			i := subfam.ID

			// cost(i, F) -> f that we are in it now
			costCurrent := 0.0
			for _, m := range fam.Members {
				costCurrent += Instance.TQ[i][m.ID].TQValue
			}

			// 2) cost(i, F') -> f' the other then this one
			bestCost := math.Inf(1)
			bestFamily := -1

			for fIdx, otherFam := range Family {
				//skipp the same fam index ( life it's good )
				if fIdx == famIndex {
					continue
				}
				var c float64 = 0
				for _, m := range otherFam.Members {
					c += Instance.TQ[i][m.ID].TQValue
				}
				if c < bestCost {
					bestCost = c
					bestFamily = fIdx
				}
			}

			gap := costCurrent - bestCost

			GainList = append(GainList, dto.Gain{
				Node:          i,
				GapValue:      gap,
				CurrentFamily: famIndex,
				BestFamily:    bestFamily,
			})
		}
	}

	return GainList, nil
}

func Impact(Family []dto.Family, Instance dto.Instance, Nodes []dto.Nodes) ([]dto.Family, error) {
	//vars
	var GainList []dto.Gain
	WorkingFamily := Family

	for {
		var err error
		GainList, err = AnalysisBored(WorkingFamily, Instance)
		if err != nil {
			return WorkingFamily, err
		}
		GainList = VeryFastAnalysis(GainList)

		bestIdx := -1
		bestJ := -1
		bestDelta := 0.0
		for idx, g := range GainList {
			if g.GapValue <= 0 {
				break
			}
			j, delta := Select(WorkingFamily, g.CurrentFamily, g.BestFamily, Instance, g.Node, g.GapValue)
			if j != -1 && delta < bestDelta {
				bestDelta = delta
				bestJ = j
				bestIdx = idx
			}
		}
		if bestIdx == -1 {
			break
		}

		g := GainList[bestIdx]
		// we need to finde there index i nthe list so we can swip them not jsut the Id of the node or we gonna swip a wrong ndoes or in very rare cases we may get in a out of range case it's rar but posiable
		iIdx := findIndex(WorkingFamily[g.CurrentFamily], g.Node)
		jIdx := findIndex(WorkingFamily[g.BestFamily], bestJ)
		if iIdx == -1 || jIdx == -1 {
			break
		}
		WorkingFamily = swap(WorkingFamily, g.CurrentFamily, g.BestFamily, Instance, iIdx, jIdx)

		hubs, err := PickHubs(WorkingFamily, Nodes)
		if err != nil {
			return []dto.Family{}, fmt.Errorf("(ERROR UwU) %v:", err)

		}
		for i := 0; i < len(WorkingFamily); i++ {
			WorkingFamily[i].Hub = hubs[i].Node.ID

		}
	}

	return WorkingFamily, nil
}
