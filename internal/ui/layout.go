package ui

// columnWidths calculates the width of each visible column given the total
// terminal width and number of visible columns.
func columnWidths(totalWidth, numColumns int) []int {
	if numColumns <= 0 {
		return nil
	}

	// Account for borders (2 chars per column).
	available := totalWidth - (numColumns * 2)
	if available < numColumns {
		available = numColumns
	}

	switch numColumns {
	case 1:
		return []int{available}
	case 2:
		// 30% / 70% split.
		first := available * 30 / 100
		if first < 20 {
			first = 20
		}
		return []int{first, available - first}
	case 3:
		// 20% / 25% / 55% split.
		first := available * 20 / 100
		if first < 16 {
			first = 16
		}
		second := available * 25 / 100
		if second < 20 {
			second = 20
		}
		return []int{first, second, available - first - second}
	default:
		w := available / numColumns
		widths := make([]int, numColumns)
		for i := range widths {
			widths[i] = w
		}
		return widths
	}
}
