package service

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/algo-project/dto"
)

// we gonna need this since we gonna convert from the famlty to (x,y) pont location so we can make our search better the out put must to be a [{node ID , X , Y}] is it new structer no it's nod it the dto.Nodes
func KMedoidsConvertore(ChosenFamily dto.Family, SpaceNodes []dto.Nodes) ([]dto.Nodes, error) {
	ChosenFamilyNodes := make([]dto.Nodes, len(ChosenFamily.Members))
	for i, member := range ChosenFamily.Members {
		if member.ID < 0 || member.ID >= len(SpaceNodes) {
			return nil, fmt.Errorf("family member %d has no space node", member.ID)
		}
		ChosenFamilyNodes[i] = dto.Nodes{ID: member.ID, Position: SpaceNodes[member.ID].Position}
	}

	return ChosenFamilyNodes, nil
}

// manhattanDistance calculates the L1 distance between two points.
func manhattanDistance(a, b dto.Position) float64 {
	return math.Abs(a.X-b.X) + math.Abs(a.Y-b.Y)
}

// KMedoids groups data points into k clusters and returns the medoid indices and cluster assignments.
func KMedoids(data []dto.Nodes, k int, maxIter int) ([]int, []int) {
	n := len(data)
	// 1. Pick k unique random indices as initial medoids
	medoids := rand.Perm(n)[:k]
	assignments := make([]int, n)

	for iter := 0; iter < maxIter; iter++ {
		changed := false

		// 2. Assign each point to the nearest medoid
		for i, point := range data {
			bestCluster := 0
			minDist := math.MaxFloat64
			for c, mIdx := range medoids {
				if d := manhattanDistance(point.Position, data[mIdx].Position); d < minDist {
					minDist = d
					bestCluster = c
				}
			}
			if assignments[i] != bestCluster {
				assignments[i] = bestCluster
				changed = true
			}
		}

		// Stop early if clusters stabilized
		if !changed && iter > 0 {
			break
		}

		// 3. Update each medoid to the point in its cluster that minimizes total distance
		for c := 0; c < k; c++ {
			var clusterIndices []int
			for i, cluster := range assignments {
				if cluster == c {
					clusterIndices = append(clusterIndices, i)
				}
			}

			bestMedoid := medoids[c]
			minTotalDist := math.MaxFloat64

			for _, candidate := range clusterIndices {
				var totalDist float64
				for _, member := range clusterIndices {
					totalDist += manhattanDistance(data[candidate].Position, data[member].Position)
				}
				if totalDist < minTotalDist {
					minTotalDist = totalDist
					bestMedoid = candidate
				}
			}
			medoids[c] = bestMedoid
		}
	}

	return medoids, assignments
}

// Hub is one picked hub node and the family (cluster) number it belongs to.
type Hub struct {
	Node    dto.Nodes
	Cluster int
}

func PickHubs(ChosenFamilys []dto.Family, SpaceNodes []dto.Nodes) ([]Hub, error) {
	hubs := make([]Hub, 0, len(ChosenFamilys))
	for i, fam := range ChosenFamilys {
		// Starting with getting every node location
		famNodes, err := KMedoidsConvertore(fam, SpaceNodes)
		if err != nil {
			return nil, fmt.Errorf("(ERROR PickHubs - KMedoidsConvertore) %w", err)
		}
		if len(famNodes) == 0 {
			return nil, fmt.Errorf("(ERROR PickHubs) family %d has no members", i)
		}

		// One medoid per family is its hub
		medoids, _ := KMedoids(famNodes, 1, 100)
		hubs = append(hubs, Hub{Node: famNodes[medoids[0]], Cluster: i})
	}

	return hubs, nil
}
