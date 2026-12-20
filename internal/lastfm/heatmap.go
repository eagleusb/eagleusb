package lastfm

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	level0 = "·"
	level1 = "░"
	level2 = "▒"
	level3 = "▓"
	level4 = "█"
)

var dayLabels = []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
var monthLabels = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

func RenderHeatmap(dailyCounts map[string]int, totalScrobbles int, weeks int) string {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	endDate := today
	startDate := today.AddDate(0, 0, -7*weeks+1)
	for startDate.Weekday() != time.Monday {
		startDate = startDate.AddDate(0, 0, -1)
	}

	grid := make([][]int, 7)
	for i := range grid {
		grid[i] = make([]int, weeks)
	}

	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		count := dailyCounts[key]
		daysSinceStart := int(d.Sub(startDate).Hours() / 24)
		weekIdx := daysSinceStart / 7
		dayIdx := daysSinceStart % 7
		if weekIdx >= 0 && weekIdx < weeks && dayIdx >= 0 && dayIdx < 7 {
			grid[dayIdx][weekIdx] = count
		}
	}

	thresholds := computeThresholds(grid)

	var b strings.Builder

	// Month header: 12 labels evenly spaced across the full width.
	// Each month gets an equal share of columns regardless of actual days.
	monthRow := make([]byte, weeks)
	for i := range monthRow {
		monthRow[i] = ' '
	}
	startMonth := int(startDate.Month()) // 1-12
	for i := 0; i < 12; i++ {
		pos := i * weeks / 12
		m := (startMonth - 1 + i) % 12
		label := monthLabels[m]
		if pos+len(label) <= len(monthRow) {
			copy(monthRow[pos:], label)
		}
	}
	b.WriteString("    ")
	b.WriteString(strings.TrimRight(string(monthRow), " "))
	b.WriteString("\n")

	// Data rows: 1 char per cell, no gaps
	for day := 0; day < 7; day++ {
		b.WriteString(fmt.Sprintf(" %s  ", dayLabels[day]))
		for w := 0; w < weeks; w++ {
			b.WriteString(intensityChar(grid[day][w], thresholds))
		}
		b.WriteString("\n")
	}

	b.WriteString(fmt.Sprintf("\n %d scrobbles in the last year", totalScrobbles))
	b.WriteString(fmt.Sprintf("  Less %s%s%s%s%s More\n", level0, level1, level2, level3, level4))

	return b.String()
}

func computeThresholds(grid [][]int) [3]int {
	var counts []int
	for _, row := range grid {
		for _, c := range row {
			if c > 0 {
				counts = append(counts, c)
			}
		}
	}
	if len(counts) == 0 {
		return [3]int{1, 2, 3}
	}
	sort.Ints(counts)
	n := len(counts)
	return [3]int{
		counts[n/4],
		counts[n/2],
		counts[3*n/4],
	}
}

func intensityChar(count int, thresholds [3]int) string {
	switch {
	case count == 0:
		return level0
	case count <= thresholds[0]:
		return level1
	case count <= thresholds[1]:
		return level2
	case count <= thresholds[2]:
		return level3
	default:
		return level4
	}
}
