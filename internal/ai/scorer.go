package ai

// Scorer provides a tiny anomaly scoring interface. In real usage replace with ML model.
type Scorer struct{}

func NewScorer() *Scorer { return &Scorer{} }

// Score computes a simple anomaly score from bytes and packets.
func (s *Scorer) Score(bytes, packets int64) float64 {
	if packets == 0 {
		return 0.0
	}
	ratio := float64(bytes) / float64(packets)
	// heuristic: very large ratio -> suspicious
	score := ratio / 1000.0
	if score > 100.0 {
		score = 100.0
	}
	return score
}
