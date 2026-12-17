package dto

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Nodes struct {
	ID int `json:"id"`
	Position
}

type NodePath struct {
	FromNode int `json:"from_node"`
	ToNode   int `json:"to_node"`
	Quantity int `json:"Quantity"`
}

type NodeGeneralData struct {
	NumberOfNodes int     `json:"numberOfNodes"`
	Alpha         float64 `json:"alpha"`
}

type TQNode struct {
	ID      int
	TQValue float64
}

type Instance struct {
	NodeInfo []Nodes
	NodeData NodeGeneralData
	T        [][]float64
	Q        [][]float64
	TQ       [][]TQNode
}
