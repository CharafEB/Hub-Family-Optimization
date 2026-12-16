package dto

type Family struct {
	Members []TQNode
	Hub     int
}

type Gain struct {
	Node          int
	GapValue      float64 // the gain value so the sort
	CurrentFamily int     // index of Family
	BestFamily    int     // index of Family

}
