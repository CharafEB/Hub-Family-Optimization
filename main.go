package main

import (
	"fmt"
	"log"

	"github.com/algo-project/dto"
	"github.com/algo-project/service"
)

func main() {
	var Nodes []dto.Nodes
	var NodesData dto.NodeGeneralData
	var NodePath []dto.NodePath
	var Instance dto.Instance

	if err := service.ReadLinesFromFile("ACC_25_Instance.txt", &Nodes, &NodesData, &NodePath); err != nil {
		log.Fatal(err)
	}

	T, err := service.Distance(Nodes)
	if err != nil {
		log.Fatal(err)

	}
	var Q [][]float64
	Instance = dto.Instance{NodeInfo: Nodes, NodeData: NodesData, T: T, Q: Q}

	fmt.Print(Instance.T[3][0])
}
