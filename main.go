package main

import (
	"fmt"
	"log"

	"github.com/algo-project/dto"
	"github.com/algo-project/service"
)

func main() {
	// Vars
	var Nodes []dto.Nodes
	var NodesData dto.NodeGeneralData
	var NodePath []dto.NodePath
	var Instance dto.Instance
	checker := make(map[int]bool)

	//read the data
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

	for i := 0; i < NodesData.NumberOfNodes; i++ {
		checker[i] = false
	}

	Family, err := service.StartFamily(Instance, &checker)
	if err != nil {
		log.Fatal(err)
	}

	hubs, err := service.PickHubs(Family, Nodes)
	if err != nil {
		log.Fatal(err)
	}

	for i := 0; i < len(Family); i++ {
		Family[i].Hub = hubs[i].Node.ID
		//fmt.Print(Family[i])
		//fmt.Print("\n")

	}

	//fmt.Print(service.ComputeTotalCost(Instance, NodesData, Family))
	GainList, err := service.Impact(Family, Instance)

	if err != nil {
		log.Fatal(err)
	}

	for _, gain := range GainList {
		fmt.Print(gain)
		fmt.Print("\n")
	}
}
