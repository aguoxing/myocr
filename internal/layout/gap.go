package layout

import (
	"math"
	"sort"
)

// gapTreeNodes sorts the blocks into reading order with Umi's gap tree
// algorithm: rows of blocks are cut by vertical gaps that run through them,
// forming a tree of columns and regions, read in preorder. Each node holds
// the blocks of its region, top to bottom.
func gapTreeNodes(bs []*block) []*gNode {
	units := append([]*block(nil), bs...)
	sort.SliceStable(units, func(i, j int) bool { return units[i].t < units[j].t })
	pageL, pageR := math.Inf(1), math.Inf(-1)
	for _, b := range units {
		pageL = math.Min(pageL, b.l)
		pageR = math.Max(pageR, b.r)
	}
	cuts, rows := gapCutsRows(units, pageL, pageR)
	root := gapLayoutTree(cuts, rows)
	var out []*gNode
	stack := []*gNode{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		out = append(out, n)
		for i := len(n.children) - 1; i >= 0; i-- {
			stack = append(stack, n.children[i])
		}
	}
	return out
}

func gapTreeSort(bs []*block) []*block {
	var out []*block
	for _, n := range gapTreeNodes(bs) {
		out = append(out, n.units...)
	}
	return out
}

// gNode is a region of the page: its columns, the blocks directly in it, and
// the regions it holds, left to right.
type gNode struct {
	xLeft, xRight float64
	rTop, rBottom int
	units         []*block
	children      []*gNode
}

type gap struct {
	l, r float64
	row  int
}

type cut struct {
	l, r        float64
	top, bottom int
}

// gapCutsRows finds the vertical cuts between columns and the rows of blocks
// they cross, as Umi's GapTree does.
func gapCutsRows(units []*block, pageL, pageR float64) ([]cut, [][]*block) {
	pageL -= 1
	pageR += 1
	var rows [][]*block
	var completed []cut
	var gaps []gap
	unitIndex, rowIndex := 0, 0
	for unitIndex < len(units) {
		unit := units[unitIndex]
		uBottom := unit.b
		row := []*block{unit}
		for i := unitIndex + 1; i < len(units); i++ {
			if units[i].t > uBottom {
				break
			}
			row = append(row, units[i])
			unitIndex = i
		}
		row = append([]*block(nil), row...)
		sort.SliceStable(row, func(i, j int) bool {
			if row[i].l != row[j].l {
				return row[i].l < row[j].l
			}
			return row[i].r < row[j].r
		})
		var rowGaps []gap
		searchStart := pageL
		for _, b := range row {
			if b.l > searchStart {
				rowGaps = append(rowGaps, gap{searchStart, b.l, rowIndex})
			}
			if b.r > searchStart {
				searchStart = b.r
			}
		}
		rowGaps = append(rowGaps, gap{searchStart, pageR, rowIndex})
		var removed []gap
		gaps, removed = updateGaps(gaps, rowGaps)
		for _, g := range removed {
			completed = append(completed, cut{g.l, g.r, g.row, rowIndex - 1})
		}
		rows = append(rows, row)
		unitIndex++
		rowIndex++
	}
	for _, g := range gaps {
		completed = append(completed, cut{g.l, g.r, g.row, len(rows) - 1})
	}
	sort.SliceStable(completed, func(i, j int) bool { return completed[i].l < completed[j].l })
	return completed, rows
}

// updateGaps narrows the gaps the rows before saw to those this row still
// has, and reports the ones that ended here.
func updateGaps(open, row []gap) (kept []gap, ended []gap) {
	keepFlags := make([]bool, len(open))
	rowFlags := make([]bool, len(row))
	for i, a := range open {
		for j, b := range row {
			l := math.Max(a.l, b.l)
			r := math.Min(a.r, b.r)
			if l <= r {
				kept = append(kept, gap{l, r, a.row})
				keepFlags[i] = true
				rowFlags[j] = true
			}
		}
	}
	for j, added := range rowFlags {
		if !added {
			kept = append(kept, row[j])
		}
	}
	for i, matched := range keepFlags {
		if !matched {
			ended = append(ended, open[i])
		}
	}
	return kept, ended
}

// gapLayoutTree builds the tree of regions from the cuts and rows.
func gapLayoutTree(cuts []cut, rows [][]*block) *gNode {
	rowsGaps := make([][]gap, len(rows))
	for _, c := range cuts {
		for r := c.top; r <= c.bottom; r++ {
			if r >= 0 && r < len(rows) {
				rowsGaps[r] = append(rowsGaps[r], gap{c.l, c.r, r})
			}
		}
	}
	root := &gNode{xLeft: cuts[0].l - 1, xRight: cuts[len(cuts)-1].r + 1, rTop: -1, rBottom: -1}
	completed := []*gNode{root}
	var now []*gNode
	complete := func(node *gNode) {
		nodeR := node.xRight - 2
		var candidates []*gNode
		maxR := -2
		for _, c := range completed {
			if nodeR < c.xLeft || nodeR > c.xRight+0.0001 {
				continue
			}
			if c.rBottom >= node.rTop {
				continue
			}
			if c.rBottom > maxR {
				maxR = c.rBottom
				candidates = []*gNode{c}
			} else if c.rBottom == maxR {
				candidates = append(candidates, c)
			}
		}
		if len(candidates) == 0 {
			completed = append(completed, node)
			return
		}
		parent := candidates[0]
		for _, c := range candidates[1:] {
			if c.xRight > parent.xRight {
				parent = c
			}
		}
		parent.children = append(parent.children, node)
		completed = append(completed, node)
	}
	for rIdx, row := range rows {
		gaps := rowsGaps[rIdx]
		var next []*gNode
		for _, node := range now {
			lFlag, rFlag, done := false, false, false
			for _, g := range gaps {
				if g.r == node.xLeft {
					lFlag = true
				}
				if g.l == node.xRight {
					rFlag = true
				}
				if (node.xLeft < g.l && g.l < node.xRight) || (node.xLeft < g.r && g.r < node.xRight) {
					done = true
					break
				}
			}
			if !lFlag || !rFlag {
				done = true
			}
			if done {
				complete(node)
			} else {
				node.rBottom = rIdx
				next = append(next, node)
			}
		}
		now = next
		uIdx, gIdx := 0, 0
		for uIdx < len(row) {
			if gIdx+1 >= len(gaps) {
				break
			}
			xL := gaps[gIdx].r
			xR := gaps[gIdx+1].l
			if row[uIdx].l+0.0001 > xR {
				gIdx++
				continue
			}
			matched := false
			for _, node := range now {
				if node.xLeft == xL && node.xRight == xR {
					node.units = append(node.units, row[uIdx])
					matched = true
					break
				}
			}
			if !matched {
				now = append(now, &gNode{xLeft: xL, xRight: xR, rTop: rIdx, rBottom: rIdx, units: []*block{row[uIdx]}})
			}
			uIdx++
		}
	}
	for _, n := range now {
		complete(n)
	}
	for _, n := range completed {
		sort.SliceStable(n.children, func(i, j int) bool { return n.children[i].xLeft < n.children[j].xLeft })
		sort.SliceStable(n.units, func(i, j int) bool { return n.units[i].t < n.units[j].t })
	}
	return root
}
