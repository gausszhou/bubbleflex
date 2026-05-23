package flex

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Direction represents the main axis direction of a flex layout.
type Direction int

const (
	Row    Direction = iota // horizontal layout
	Column                  // vertical layout
)

// Align represents alignment, matching CSS flexbox justify-content values.
type Align int

const (
	Start        Align = iota // flex-start
	End                      // flex-end
	Center                   // center
	SpaceBetween             // space-between
	SpaceAround              // space-around
	SpaceEvenly              // space-evenly
)

// Flex is a flex layout builder that arranges strings.
type Flex struct {
	direction      Direction
	justifyContent Align
	gap            int
	width          int
	height         int
}

// New creates a new Flex layout with the given direction.
func New(d Direction) *Flex {
	return &Flex{direction: d}
}

// JustifyContent sets how items are aligned along the main axis.
func (f *Flex) JustifyContent(a Align) *Flex {
	f.justifyContent = a
	return f
}

// Gap sets the spacing (number of cells/lines) between items.
func (f *Flex) Gap(n int) *Flex {
	if n < 0 {
		n = 0
	}
	f.gap = n
	return f
}

// Width sets the container width for row layouts.
func (f *Flex) Width(n int) *Flex {
	if n < 0 {
		n = 0
	}
	f.width = n
	return f
}

// Height sets the container height for column layouts.
func (f *Flex) Height(n int) *Flex {
	if n < 0 {
		n = 0
	}
	f.height = n
	return f
}

// Join renders the flex layout by joining the given strings.
func (f *Flex) Join(items ...string) string {
	if len(items) == 0 {
		return ""
	}
	if f.direction == Column {
		return f.joinColumn(items)
	}
	return f.joinRow(items)
}

func (f *Flex) joinRow(items []string) string {
	n := len(items)

	maxH := 0
	contentW := 0
	for _, item := range items {
		w := lipgloss.Width(item)
		h := lipgloss.Height(item)
		contentW += w
		if h > maxH {
			maxH = h
		}
	}

	padded := make([]string, n)
	for i, item := range items {
		padded[i] = padVertical(item, maxH, f.justifyContent)
	}

	containerW := f.width
	if containerW <= 0 {
		containerW = contentW
	}

	edgeB, gaps, edgeA := f.distribute(n, contentW, containerW)

	var result []string
	if edgeB > 0 {
		result = append(result, gapH(edgeB, maxH))
	}
	for i, item := range padded {
		result = append(result, item)
		if i < n-1 && gaps[i] > 0 {
			result = append(result, gapH(gaps[i], maxH))
		}
	}
	if edgeA > 0 {
		result = append(result, gapH(edgeA, maxH))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, result...)
}

func (f *Flex) joinColumn(items []string) string {
	n := len(items)

	maxW := 0
	contentH := 0
	for _, item := range items {
		w := lipgloss.Width(item)
		h := lipgloss.Height(item)
		contentH += h
		if w > maxW {
			maxW = w
		}
	}

	padded := make([]string, n)
	for i, item := range items {
		padded[i] = padHorizontal(item, maxW, f.justifyContent)
	}

	containerH := f.height
	if containerH <= 0 {
		containerH = contentH
	}

	edgeB, gaps, edgeA := f.distribute(n, contentH, containerH)

	var result []string
	if edgeB > 0 {
		result = append(result, gapV(edgeB, maxW))
	}
	for i, item := range padded {
		result = append(result, item)
		if i < n-1 && gaps[i] > 0 {
			result = append(result, gapV(gaps[i], maxW))
		}
	}
	if edgeA > 0 {
		result = append(result, gapV(edgeA, maxW))
	}
	return lipgloss.JoinVertical(lipgloss.Left, result...)
}

// distribute computes edgeBefore, gaps (len=n-1), and edgeAfter so that
// total = edgeBefore + sum(items) + sum(gaps) + edgeAfter == container.
func (f *Flex) distribute(n, content, container int) (int, []int, int) {
	if n <= 0 {
		return 0, nil, 0
	}

	fixedGaps := 0
	if n > 1 {
		fixedGaps = f.gap * (n - 1)
	}
	remaining := container - content - fixedGaps
	if remaining < 0 {
		remaining = 0
	}

	switch f.justifyContent {
	case Start:
		return 0, fixedGapSlice(n, f.gap), remaining

	case End:
		return remaining, fixedGapSlice(n, f.gap), 0

	case Center:
		b := remaining / 2
		return b, fixedGapSlice(n, f.gap), remaining - b

	case SpaceBetween:
		if n <= 1 {
			return 0, nil, remaining
		}
		gaps := make([]int, n-1)
		extra := remaining
		if extra > 0 {
			g := extra / (n - 1)
			for i := range gaps {
				gaps[i] = f.gap + g
			}
			rem := extra - g*(n-1)
			for i := 0; i < rem; i++ {
				gaps[i]++
			}
		} else {
			for i := range gaps {
				gaps[i] = f.gap
			}
		}
		return 0, gaps, 0

	case SpaceAround:
		gaps := make([]int, n-1)
		edgeB, edgeA := 0, 0
		if n == 1 {
			b := remaining / 2
			return b, gaps, remaining - b
		}
		if remaining > 0 {
			totalUnits := n * 2
			unit := remaining / totalUnits
			edgeB = unit
			edgeA = unit
			for i := range gaps {
				gaps[i] = f.gap + unit*2
			}
			leftover := remaining - unit*totalUnits
			for leftover > 0 {
				for i := 0; i < n-1 && leftover > 0; i++ {
					gaps[i]++
					leftover--
				}
				if leftover > 0 {
					edgeB++
					leftover--
				}
				if leftover > 0 {
					edgeA++
					leftover--
				}
			}
		} else {
			for i := range gaps {
				gaps[i] = f.gap
			}
		}
		return edgeB, gaps, edgeA

	case SpaceEvenly:
		gaps := make([]int, n-1)
		edgeB, edgeA := 0, 0
		if n == 1 {
			b := remaining / 2
			return b, gaps, remaining - b
		}
		if remaining > 0 {
			totalUnits := n + 1
			unit := remaining / totalUnits
			edgeB = unit
			edgeA = unit
			for i := range gaps {
				gaps[i] = f.gap + unit
			}
			leftover := remaining - unit*totalUnits
			for leftover > 0 {
				for i := 0; i < n-1 && leftover > 0; i++ {
					gaps[i]++
					leftover--
				}
				if leftover > 0 {
					edgeB++
					leftover--
				}
				if leftover > 0 {
					edgeA++
					leftover--
				}
			}
		} else {
			for i := range gaps {
				gaps[i] = f.gap
			}
		}
		return edgeB, gaps, edgeA
	}

	return 0, fixedGapSlice(n, f.gap), 0
}

func fixedGapSlice(n, gap int) []int {
	if n <= 1 {
		return nil
	}
	gaps := make([]int, n-1)
	for i := range gaps {
		gaps[i] = gap
	}
	return gaps
}

// padVertical pads str to the given height, placing it according to align.
func padVertical(str string, height int, align Align) string {
	h := lipgloss.Height(str)
	if h >= height {
		return str
	}
	diff := height - h
	switch align {
	case End:
		return strings.Repeat("\n", diff) + str
	case Center, SpaceAround, SpaceEvenly:
		top := diff / 2
		bottom := diff - top
		return strings.Repeat("\n", top) + str + strings.Repeat("\n", bottom)
	default:
		return str + strings.Repeat("\n", diff)
	}
}

// padHorizontal pads each line of str to the given width.
func padHorizontal(str string, width int, align Align) string {
	lines := strings.Split(str, "\n")
	for i, line := range lines {
		w := lipgloss.Width(line)
		if w >= width {
			continue
		}
		diff := width - w
		switch align {
		case End:
			lines[i] = strings.Repeat(" ", diff) + line
		case Center, SpaceAround, SpaceEvenly:
			left := diff / 2
			right := diff - left
			lines[i] = strings.Repeat(" ", left) + line + strings.Repeat(" ", right)
		default:
			lines[i] = line + strings.Repeat(" ", diff)
		}
	}
	return strings.Join(lines, "\n")
}

// gapH creates a horizontal gap: n spaces on each of the given lines.
func gapH(n, height int) string {
	lines := make([]string, height)
	spaces := strings.Repeat(" ", n)
	for i := range lines {
		lines[i] = spaces
	}
	return strings.Join(lines, "\n")
}

// gapV creates a vertical gap: n empty lines padded to width.
func gapV(n, width int) string {
	parts := make([]string, n)
	spaces := strings.Repeat(" ", width)
	for i := range parts {
		parts[i] = spaces
	}
	return strings.Join(parts, "\n")
}
