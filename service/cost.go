package service

import "github.com/algo-project/dto"

func ComputeTotalCost(Instance dto.Instance, NodeGeneralData dto.NodeGeneralData, families []dto.Family) float64 {
	n := NodeGeneralData.NumberOfNodes
	hubOf := make([]int, n)
	for _, fam := range families {
		for _, member := range fam.Members {
			hubOf[member.ID] = fam.Hub
		}
	}

	totalCost := 0.0
	for i := 0; i < n; i++ {
		h1 := hubOf[i]
		for j := 0; j < n; j++ {
			h2 := hubOf[j]
			totalCost += Instance.Q[i][j] * Instance.T[i][h1]
			totalCost += Instance.Q[i][j] * NodeGeneralData.Alpha * Instance.T[h1][h2]
			totalCost += Instance.Q[i][j] * Instance.T[h2][j]
		}
	}
	return totalCost
}
