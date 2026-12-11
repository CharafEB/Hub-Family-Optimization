package service

import (
	"fmt"

	"github.com/algo-project/dto"
)

// type Family struct {
// 	Seed    int
// 	Members []int
// 	Hub     int
// }

// seting up the starter famliys
func StartFamily(Instance dto.Instance) (error, []dto.Family) {
	if len(Instance.TQ) > Instance.NodeData.NumberOfNodes {
		return fmt.Errorf("there is a problem in the size of the inputes"), []dto.Family{}
	}
	for index, TQNodeArr := range Instance.TQ {
		
	}

	return nil, []dto.Family{}
}
