package service

import "github.com/algo-project/dto"

// seting up the starter famliys
func StartFamily(Instance dto.Instance) error {
	n := len(Instance.Q)
	TQ := make([][]float64, n)
	for i := range TQ {
		TQ[i] = make([]float64, n)
	}

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			TQ[i][j] = Instance.T[i][j] * (Instance.Q[i][j] + Instance.Q[j][i])
		}

	}
	return nil
}
