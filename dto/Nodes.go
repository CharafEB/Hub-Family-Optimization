package dto

type Nodes struct {
	ID int     `json:"id"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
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

type Instance struct {
	NodeInfo []Nodes
	NodeData NodeGeneralData
	T        [][]float64
	Q        [][]float64
}
