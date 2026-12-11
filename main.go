package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/algo-project/dto"
)

func readLinesFromFile(path string, Node *[]dto.Nodes, NodesData *dto.NodeGeneralData, NodePath *[]dto.NodePath) error {
	fileHandle, err := os.Open(path)
	if err != nil {
		return err
	}
	defer fileHandle.Close()
	//the file reader in the memory
	scanner := bufio.NewScanner(fileHandle)

	//the loop status
	mode := "none"

	//Creating our arr
	var Nodestmp []dto.Nodes
	var NodesPathtmp []dto.NodePath

	for scanner.Scan() {
		words := strings.Fields(scanner.Text())

		if len(words) == 0 {
			mode = "none"
			continue
		}

		if words[0] == "/numberOfNodes" {
			mode = "NodeGeneralData"
		}

		if words[0] == "node" {
			mode = "Nodes"
		}

		if words[0] == "fromNode" {
			*Node = Nodestmp
			mode = "NodePath"
		}

		switch mode {
		case "Nodes":
			if words[0] == "node" {
				break
			}

			// set up the data be for passing them to the new arr fo the node strcut so every thing would be clean to use later on
			id, err := strconv.Atoi(words[0])
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}
			x, err := strconv.ParseFloat(strings.Replace(words[1], ",", ".", -1), 64)
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}
			y, err := strconv.ParseFloat(strings.Replace(words[2], ",", ".", -1), 64)
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}
			//passing the data to the tmp arr so we can pas it the reall add
			Nodestmp = append(Nodestmp, dto.Nodes{ID: id, X: x, Y: y})

		case "NodeGeneralData":

			numberOfNodes, err := strconv.Atoi(words[1])
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}
			alpha, err := strconv.ParseFloat(strings.Replace(words[4], ",", ".", -1), 64)
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}
			NodeTmp := dto.NodeGeneralData{
				NumberOfNodes: numberOfNodes,
				Alpha:         alpha,
			}

			*NodesData = NodeTmp

		case "NodePath":
			if words[0] == "fromNode" {
				break
			}
			fromNode, err := strconv.Atoi(words[0])
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}
			toNode, err := strconv.Atoi(words[1])
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}
			qOfNode, err := strconv.Atoi(words[2])
			if err != nil {
				return fmt.Errorf("scan file %s: %w", path, err)

			}

			NodesPathtmp = append(NodesPathtmp, dto.NodePath{FromNode: fromNode, ToNode: toNode, Quantity: qOfNode})

		default:
			break
		}

	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan file %s: %w", path, err)
	}
	*Node = Nodestmp
	*NodePath = NodesPathtmp
	return nil
}

func main() {
	var Nodes []dto.Nodes
	var NodesData dto.NodeGeneralData
	var NodePath []dto.NodePath

	if err := readLinesFromFile("ACC_25_Instance.txt", &Nodes, &NodesData, &NodePath); err != nil {
		log.Fatal(err)
	}

	fmt.Print(Nodes)
	fmt.Print("\n")

	fmt.Print(NodesData)
	fmt.Print("\n")

	fmt.Print(NodePath)

}
