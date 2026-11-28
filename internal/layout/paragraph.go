package layout

import (
	"math"
	"sort"
	"strings"
)

// paraUnit is a visual line fed to the paragraph analysis.
type paraUnit struct {
	text        string
	first, last rune
	l, t, r, b  float64
}

const paraThreshold = 1.2 // Umi's TH: how many line heights edges may differ

// paragraphText reads the lines as paragraphs: lines of one paragraph join
// with word separators, and each paragraph ends with a newline.
func paragraphText(units []paraUnit) string {
	if len(units) == 0 {
		return ""
	}
	units = append([]paraUnit(nil), units...)
	sort.SliceStable(units, func(i, j int) bool { return units[i].t < units[j].t })

	paras := mergeSingleLines(splitParagraphs(units))

	var out strings.Builder
	for _, para := range paras {
		for i, u := range para {
			out.WriteString(u.text)
			if i < len(para)-1 {
				out.WriteString(separator(string(u.last), string(para[i+1].first)))
			} else {
				out.WriteByte('\n')
			}
		}
	}
	return out.String()
}

// splitParagraphs groups consecutive lines whose left and right edges and
// line spacing match, as Umi's ParagraphParse does.
func splitParagraphs(units []paraUnit) [][]paraUnit {
	var paras [][]paraUnit
	paraL, paraR := units[0].l, units[0].r
	lineH := units[0].b - units[0].t
	lineS := math.NaN()
	cur := []paraUnit{units[0]}
	paraBottom := units[0].b
	for _, u := range units[1:] {
		h := u.b - u.t
		ls := u.t - paraBottom
		same := math.Abs(paraL-u.l) <= lineH*paraThreshold &&
			math.Abs(paraR-u.r) <= lineH*paraThreshold &&
			(math.IsNaN(lineS) || ls < lineS+lineH*0.5)
		if same {
			paraL = (paraL + u.l) / 2
			paraR = (paraR + u.r) / 2
			lineH = (lineH + h) / 2
			if math.IsNaN(lineS) {
				lineS = ls
			} else {
				lineS = (lineS + ls) / 2
			}
			cur = append(cur, u)
		} else {
			paras = append(paras, cur)
			cur = []paraUnit{u}
			paraL, paraR, lineH = u.l, u.r, h
			lineS = math.NaN()
		}
		paraBottom = u.b
	}
	return append(paras, cur)
}

// mergeSingleLines folds a paragraph of one line into its neighbour above or
// below when its edges make it read as their first or last sentence.
func mergeSingleLines(paras [][]paraUnit) [][]paraUnit {
	spaces := make([]float64, len(paras))
	for i, p := range paras {
		spaces[i] = math.NaN()
		if len(p) > 1 {
			total := 0.0
			for j := 1; j < len(p); j++ {
				total += p[j].t - p[j-1].b
			}
			spaces[i] = total / float64(len(p)-1)
		}
	}
	for i := len(paras) - 1; i >= 0; i-- {
		para := paras[i]
		if len(para) != 1 {
			continue
		}
		u := para[0]
		upFlag, downFlag := false, false
		if i > 0 {
			up := paras[i-1][len(paras[i-1])-1]
			upH := up.b - up.t
			upFlag = math.Abs(up.l-u.l) <= upH*paraThreshold && u.r <= up.r+upH*paraThreshold
			if !math.IsNaN(spaces[i-1]) && u.t-up.b > spaces[i-1]+upH*0.5 {
				upFlag = false
			}
		}
		if i < len(paras)-1 {
			down := paras[i+1][0]
			downH := down.b - down.t
			if down.l-downH*paraThreshold <= u.l && u.l <= down.l+downH*(1+paraThreshold) {
				if len(paras[i+1]) > 1 {
					downFlag = math.Abs(down.r-u.r) <= downH*paraThreshold
				} else {
					downFlag = down.r-downH*paraThreshold < u.r
				}
			}
			if !math.IsNaN(spaces[i+1]) && down.t-u.b > spaces[i+1]+downH*0.5 {
				downFlag = false
			}
		}
		switch {
		case upFlag && downFlag:
			if u.t-paras[i-1][len(paras[i-1])-1].b < paras[i+1][0].t-u.b {
				paras[i-1] = append(paras[i-1], u)
			} else {
				paras[i+1] = append([]paraUnit{u}, paras[i+1]...)
			}
		case upFlag:
			paras[i-1] = append(paras[i-1], u)
		case downFlag:
			paras[i+1] = append([]paraUnit{u}, paras[i+1]...)
		}
		if upFlag || downFlag {
			paras = append(paras[:i], paras[i+1:]...)
			spaces = append(spaces[:i], spaces[i+1:]...)
		}
	}
	return paras
}
