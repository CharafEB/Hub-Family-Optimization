package main

import (
	"log"

	"github.com/algo-project/dto"
	"github.com/algo-project/service"
)

func VeryFast(arr []int) error {
	
	return nil
}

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
	Q, err := service.Quantity(NodePath, NodesData)
	if err != nil {
		log.Fatal(err)

	}

	Instance = dto.Instance{NodeInfo: Nodes, NodeData: NodesData, T: T, Q: Q}
	TQ, err := service.TQMatrice(Instance)
	if err != nil {
		log.Fatal(err)
	}
	Instance = dto.Instance{NodeInfo: Nodes, NodeData: NodesData, T: T, Q: Q, TQ: TQ}

}
