package handler

// WinProbRequest ist der JSON-Body von POST /winprob (Spec 5).
type WinProbRequest struct {
	PlayerCards []string `json:"playerCards"`
	Board       []string `json:"board"`
	NoOfPlayers int      `json:"noOfPlayers"`
	Iterations  int      `json:"iterations"`
	CountMethod string   `json:"countMethod"`
}
