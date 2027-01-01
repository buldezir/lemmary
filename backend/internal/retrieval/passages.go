package retrieval

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"lemmary/backend/internal/strutil"
)

const (
	// Three short verbatim passages is where a hit stops being a filename and
	// starts being evidence, without the result list turning into a read.
	MaxPassagesPerDocument = 3

	// Below the floor a passage cannot carry a figure and its label; above the
	// ceiling one document crowds out the rest.
	minPassageBudget = 240
	midPassageBudget = 700
	maxPassageBudget = 1500

	// From here on a passage may take whatever the ones after it do not need.
	wholeChunkBudget = 1200
)

// Page is 0 while no OCR provider preserves page boundaries.
type Passage struct {
	Page      int
	StartByte int
	EndByte   int
	Text      string
}

// SelectPassages fuses the dense and lexical chunk lists for one document and
// keeps the best few. Either list may be empty.
//
// Offsets that no longer fit ocrText are dropped rather than clamped: they
// chunk an older revision of the text, and a clamped slice of the current one
// is a quote from nowhere.
func SelectPassages(ocrText string, dense, lexical []ChunkHit, budgetBytes int) []Passage {
	if budgetBytes <= 0 {
		return nil
	}

	narrowed := map[string]string{}
	for _, hit := range lexical {
		narrowed[chunkKey(hit)] = strings.TrimSpace(hit.Text)
	}

	byKey := map[string]ChunkHit{}
	rank := func(hits []ChunkHit) []Ranked {
		out := make([]Ranked, 0, len(hits))
		for _, hit := range hits {
			key := chunkKey(hit)
			// First list to mention a chunk owns its text: dense is passed
			// first with stored chunk text, lexical may carry only a fragment.
			if _, ok := byKey[key]; !ok {
				byKey[key] = hit
			}
			out = append(out, Ranked{ID: key, Score: hit.Score})
		}
		return out
	}

	fused := RRF(rank(dense), rank(lexical))
	if len(fused) == 0 {
		return nil
	}

	// Resolve first, then spend: a chunk with stale offsets must not eat a slot.
	texts := make([]ChunkHit, 0, MaxPassagesPerDocument)
	for _, item := range fused {
		if len(texts) == MaxPassagesPerDocument {
			break
		}
		hit := byKey[item.ID]
		text := passageText(ocrText, hit)
		if text == "" {
			continue
		}
		hit.Text = text
		texts = append(texts, hit)
	}
	if len(texts) == 0 {
		return nil
	}

	per := max(budgetBytes/len(texts), minPassageBudget)
	reserved := 0
	need := func(hit ChunkHit) int {
		if match := narrowed[chunkKey(hit)]; match != "" {
			return min(len(match), per)
		}
		return min(len(hit.Text), minPassageBudget)
	}
	for _, hit := range texts {
		reserved += need(hit)
	}

	passages := make([]Passage, 0, len(texts))
	spent := 0
	for _, hit := range texts {
		left := budgetBytes - spent
		if left <= 0 {
			break
		}
		limit := min(per, left)
		reserved -= need(hit)
		if budgetBytes >= wholeChunkBudget {
			limit = left - reserved
		}
		text := hit.Text
		if len(text) > limit {
			text = strutil.FirstNonEmpty(narrowed[chunkKey(hit)], text)
		}
		if len(text) > limit {
			// The ellipsis is part of what is spent.
			text = strings.TrimSpace(strutil.Truncate(text, limit-len(strutil.Ellipsis))) + strutil.Ellipsis
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		spent += len(text)
		passages = append(passages, Passage{
			Page:      hit.Page,
			StartByte: hit.StartByte,
			EndByte:   hit.EndByte,
			Text:      text,
		})
	}
	return passages
}

func chunkKey(hit ChunkHit) string {
	return hit.DocumentID + "\x00" + strconv.Itoa(hit.Ord)
}

// The chunk's own text when it has one, else the slice its offsets point at.
func passageText(ocrText string, hit ChunkHit) string {
	if text := strings.TrimSpace(hit.Text); text != "" {
		return text
	}
	if hit.StartByte < 0 || hit.EndByte <= hit.StartByte || hit.EndByte > len(ocrText) {
		return ""
	}
	start, end := hit.StartByte, hit.EndByte
	for start > 0 && start < len(ocrText) && !utf8.RuneStart(ocrText[start]) {
		start--
	}
	for end < len(ocrText) && !utf8.RuneStart(ocrText[end]) {
		end++
	}
	return strings.TrimSpace(ocrText[start:end])
}

// Kept either side of a matched term: enough for the sentence around a figure.
const snippetContextBytes = 200

// LexicalChunks centres passage-sized candidates on where the query's terms
// actually occur, so each carries real offsets back into the document. Terms
// that do not literally occur produce nothing, and the caller falls back to the
// index's own highlight.
func LexicalChunks(documentID, ocrText, query string, max int) []ChunkHit {
	if max <= 0 || ocrText == "" {
		return nil
	}
	terms := locatingTerms(ocrText, query)
	if len(terms) == 0 {
		return nil
	}

	windows := Windows(ocrText, nil)
	ranked := TermOverlap(ocrText, windows, query)
	byOrd := map[string]Window{}
	for _, w := range windows {
		byOrd[strconv.Itoa(w.Ord)] = w
	}

	hits := make([]ChunkHit, 0, max)
	for _, item := range ranked {
		if len(hits) == max {
			break
		}
		w, ok := byOrd[item.ID]
		if !ok {
			continue
		}
		start, end := narrowToMatch(ocrText, w, terms)
		if end <= start {
			continue
		}
		hits = append(hits, ChunkHit{
			DocumentID: documentID,
			Ord:        w.Ord,
			Page:       w.Page,
			Score:      item.Score,
			StartByte:  start,
			EndByte:    end,
			Text:       strings.TrimSpace(ocrText[start:end]),
		})
	}
	return hits
}

// Narrow shrinks each chunk hit to the text around the query's terms: a chunk
// is sized for embedding, not quoting, so a budget paying for a third of one
// would otherwise quote its opening. A hit whose terms cannot be located is
// passed through as it came, because a coarse quote is still evidence.
func Narrow(ocrText, query string, hits []ChunkHit) []ChunkHit {
	if len(hits) == 0 {
		return nil
	}
	terms := locatingTerms(ocrText, query)
	out := make([]ChunkHit, 0, len(hits))
	for _, hit := range hits {
		narrowed := hit
		if len(terms) > 0 {
			w := Window{Ord: hit.Ord, Page: hit.Page, StartByte: hit.StartByte, EndByte: hit.EndByte}
			if start, end := narrowToMatch(ocrText, w, terms); end > start {
				narrowed.StartByte = start
				narrowed.EndByte = end
				narrowed.Text = strings.TrimSpace(ocrText[start:end])
			}
		}
		out = append(out, narrowed)
	}
	return out
}

// Shrinks a window around its first matched term, so a passage quotes the match
// rather than whatever happened to start the window.
func narrowToMatch(ocrText string, w Window, terms []string) (int, int) {
	if w.StartByte < 0 || w.EndByte <= w.StartByte || w.EndByte > len(ocrText) {
		return 0, 0
	}
	lower := strings.ToLower(ocrText[w.StartByte:w.EndByte])
	at, width := densestMatch(lower, terms)
	if at < 0 {
		return 0, 0
	}
	start := max(alignForward(ocrText, w.StartByte+at-snippetContextBytes), w.StartByte)
	end := min(alignForward(ocrText, w.StartByte+at+width+snippetContextBytes), w.EndByte)
	return start, end
}

// Under this length a term is as likely an article or a preposition as a word
// worth quoting for.
const minNarrowTermRunes = 4

// locatingTerms is the query's terms that say where to quote from: its longer
// ones, and the short ones (VAT, BMW) only when the text has none of those.
func locatingTerms(ocrText, query string) []string {
	var long, short []string
	for _, term := range focusTerms(query) {
		if shortTerm(term) {
			short = append(short, term)
		} else {
			long = append(long, term)
		}
	}
	if len(short) == 0 {
		return long
	}
	lower := strings.ToLower(ocrText)
	if slices.ContainsFunc(long, func(term string) bool { return strings.Contains(lower, term) }) {
		return long
	}
	return short
}

func shortTerm(term string) bool {
	return utf8.RuneCountInString(term) < minNarrowTermRunes &&
		!strings.ContainsFunc(term, unicode.IsDigit) && !strutil.HasCJK(term)
}

type termMatch struct{ at, width, term int }

// termMatches lists where the terms occur. A short one counts only at the
// start of a word: "vat" is in "private" too.
func termMatches(lower string, terms []string) []termMatch {
	var matches []termMatch
	for n, term := range terms {
		short := shortTerm(term)
		for from := 0; ; {
			i := strings.Index(lower[from:], term)
			if i < 0 {
				break
			}
			at := from + i
			before, _ := utf8.DecodeLastRuneInString(lower[:at])
			if !short || (!unicode.IsLetter(before) && !unicode.IsDigit(before)) {
				matches = append(matches, termMatch{at, len(term), n})
			}
			from = at + len(term)
		}
	}
	return matches
}

// densestMatch is the occurrence with the most other terms around it.
func densestMatch(lower string, terms []string) (int, int) {
	matches := termMatches(lower, terms)
	best, bestAt, bestWidth := 0, -1, 0
	for _, m := range matches {
		near := map[int]struct{}{}
		for _, other := range matches {
			if other.at >= m.at-snippetContextBytes && other.at <= m.at+snippetContextBytes {
				near[other.term] = struct{}{}
			}
		}
		if len(near) > best {
			best, bestAt, bestWidth = len(near), m.at, m.width
		}
	}
	return bestAt, bestWidth
}

// PassageBudgetAt is how many bytes the hit at rank, from 0, may quote: the
// first hits enough to answer from, the rest enough to judge whether to read.
func PassageBudgetAt(rank int) int {
	switch {
	case rank < 10:
		return maxPassageBudget
	case rank < 25:
		return midPassageBudget
	}
	return minPassageBudget
}
