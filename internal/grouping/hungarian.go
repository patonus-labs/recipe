package grouping

import "math"

// optimalAssignment maximizes the total score in a square matrix and returns
// the assigned column for each row. It is the Hungarian algorithm with
// potentials, run on a negated score matrix.
func optimalAssignment(scores [][]float64) []int {
	n := len(scores)
	if n == 0 {
		return nil
	}

	maxScore := scores[0][0]
	for i := range scores {
		for j := range scores[i] {
			if scores[i][j] > maxScore {
				maxScore = scores[i][j]
			}
		}
	}

	cost := make([][]float64, n)
	for i := range scores {
		cost[i] = make([]float64, len(scores[i]))
		for j := range scores[i] {
			cost[i][j] = maxScore - scores[i][j]
		}
	}

	// 1-based potentials and matching, following the standard O(n^3)
	// Hungarian implementation. p[j] is the row assigned to column j.
	u := make([]float64, n+1)
	v := make([]float64, n+1)
	p := make([]int, n+1)
	way := make([]int, n+1)

	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]float64, n+1)
		used := make([]bool, n+1)
		for j := 0; j <= n; j++ {
			minv[j] = math.Inf(1)
		}

		for {
			used[j0] = true
			i0 := p[j0]
			delta := math.Inf(1)
			j1 := 0

			for j := 1; j <= n; j++ {
				if used[j] {
					continue
				}
				current := cost[i0-1][j-1] - u[i0] - v[j]
				if current < minv[j] {
					minv[j] = current
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
			}

			for j := 0; j <= n; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}

			j0 = j1
			if p[j0] == 0 {
				break
			}
		}

		for {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
			if j0 == 0 {
				break
			}
		}
	}

	assignment := make([]int, n)
	for j := 1; j <= n; j++ {
		if p[j] != 0 {
			assignment[p[j]-1] = j - 1
		}
	}
	return assignment
}
