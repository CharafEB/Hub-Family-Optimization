package service

import (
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

func analysisBored(Family []dto.Family, Instance dto.Instance) ([]dto.Gain, error) {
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

func Impact(Family []dto.Family, Instance dto.Instance) ([]dto.Gain, error) {

	GainList, err := analysisBored(Family, Instance)

	if err != nil {
		return []dto.Gain{}, err
	}
	GainList = VeryFastAnalysis(GainList)
	return GainList, nil
}
