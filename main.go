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

	if err := service.ReadLinesFromFile("ACC_25_Instance.txt", &Nodes, &NodesData, &NodePath); err != nil {
		log.Fatal(err)
	}

	// fmt.Print(Nodes)
	// fmt.Print("\n")

	fmt.Print(NodesData)
	fmt.Print("\n")

}
