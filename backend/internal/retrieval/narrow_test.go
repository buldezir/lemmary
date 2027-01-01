package retrieval

import (
	"strings"
	"testing"
)

func TestNarrowShrinksAChunkToItsMatch(t *testing.T) {
	head := strings.Repeat("Vorspann ohne Bedeutung. ", 30)
	text := head + "Die monatliche Kaltmiete beträgt 1234 EUR. " +
		strings.Repeat("Nachspann ohne Bedeutung. ", 30)

	chunk := ChunkHit{DocumentID: "doc1", Ord: 0, StartByte: 0, EndByte: len(text), Text: text}
	got := Narrow(text, "Kaltmiete", []ChunkHit{chunk})
	if len(got) != 1 {
		t.Fatalf("got = %#v", got)
	}
	if !strings.Contains(got[0].Text, "1234 EUR") {
		t.Fatalf("the narrowed passage lost the match: %q", got[0].Text)
	}
	if len(got[0].Text) >= len(text) {
		t.Fatalf("nothing was narrowed: %d of %d bytes", len(got[0].Text), len(text))
	}
	if got[0].StartByte < 0 || got[0].EndByte > len(text) || got[0].EndByte <= got[0].StartByte {
		t.Fatalf("offsets no longer point into the document: %+v", got[0])
	}
	if text[got[0].StartByte:got[0].EndByte] == "" {
		t.Fatal("offsets do not slice the text they came from")
	}
}

func TestNarrowKeepsWhatItCannotLocate(t *testing.T) {
	text := "Die monatliche Kaltmiete beträgt 1234 EUR."

	// Stale offsets: the chunk was cut from a longer revision of the text.
	stale := ChunkHit{DocumentID: "doc1", StartByte: 9000, EndByte: 9500, Text: "stored copy"}
	got := Narrow(text, "Kaltmiete", []ChunkHit{stale})
	if len(got) != 1 || got[0].Text != "stored copy" {
		t.Fatalf("a hit with stale offsets should pass through untouched: %#v", got)
	}

	// A chunk that matched by meaning rather than by any word in the query.
	dense := ChunkHit{DocumentID: "doc1", StartByte: 0, EndByte: len(text), Text: text}
	kept := Narrow(text, "Selbstbeteiligung", []ChunkHit{dense})
	if len(kept) != 1 || kept[0].Text != text {
		t.Fatalf("a hit with no locatable term should pass through untouched: %#v", kept)
	}

	if Narrow(text, "Kaltmiete", nil) != nil {
		t.Fatal("no hits in, no hits out")
	}
}

// A short word locates the quote when the query has nothing longer to go by,
// and never by sitting inside another word.
func TestShortTermsLocateWhenNothingLongerDoes(t *testing.T) {
	head := strings.Repeat("A private letter for the innovation team. ", 30)
	tail := strings.Repeat("Kind regards and thanks. ", 30)
	for query, sentence := range map[string]string{
		"VAT":            "VAT charged: 190 EUR. ",
		"BMW":            "Your BMW: 190 EUR. ",
		"VAT Umsatz":     "VAT charged: 190 EUR. ",
		"发票 金额":          "发票金额 190 EUR. ",
		"invoice of 190": "The invoice is for 190 EUR. ",
	} {
		text := head + sentence + tail
		hits := LexicalChunks("doc1", text, query, 1)
		if len(hits) != 1 || !strings.Contains(hits[0].Text, "190 EUR") {
			t.Errorf("%s: LexicalChunks = %#v", query, hits)
		}
		chunk := ChunkHit{DocumentID: "doc1", EndByte: len(text), Text: text}
		if got := Narrow(text, query, []ChunkHit{chunk}); !strings.Contains(got[0].Text, "190 EUR") || len(got[0].Text) >= len(text) {
			t.Errorf("%s: Narrow = %q", query, got[0].Text)
		}
	}

	// With a longer word to go by, an article is not worth a quote.
	text := strings.Repeat("Der Vertrag und die Anlage. ", 60) + "Die Kaltmiete beträgt 1234 EUR."
	for _, hit := range LexicalChunks("doc1", text, "die Kaltmiete", 3) {
		if !strings.Contains(hit.Text, "Kaltmiete") {
			t.Errorf("quoted for an article: %q", hit.Text)
		}
	}
}
