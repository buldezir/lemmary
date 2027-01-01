package appapi

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"lemmary/backend/internal/ai"
)

// The helper model's share of a read: choices about what the research model
// should carry, not guesses at any model's context window. Under both
// thresholds a read passes through as text, since on a needle question the
// exact wording is what the answer quotes.
const (
	// distillThresholdBytes is the most text one read may put into the
	// research conversation as-is. About eight thousand tokens.
	distillThresholdBytes = 32000
	// distillMinDocs is the most documents one read may pass through as text,
	// however short: past a handful the model is surveying, and notes serve
	// a survey better.
	distillMinDocs = 5

	// helperInputBytes assumes a helper window of 250k tokens or more, so
	// most documents go in whole; only past this is one excerpted first.
	helperInputBytes = 400_000
	// helperBatchBytes lets several short documents share a call, so a read
	// of twenty letters is a few calls, not twenty.
	helperBatchBytes = 300_000
	// helperBatchDocs bounds a batch by its answer: every document costs a
	// row of output, and generation, not reading, is what runs a batch of
	// eighty short invoices past the helper's timeout.
	helperBatchDocs = 15
	// helperRetryDocs is the same for documents a call left out of its answer.
	helperRetryDocs   = 5
	helperConcurrency = 4
)

func shouldDistill(docs []ai.DocumentContent) bool {
	if len(docs) > distillMinDocs {
		return true
	}
	total := 0
	for _, doc := range docs {
		total += len(doc.Text)
	}
	return total > distillThresholdBytes
}

// distillDocuments returns documents with notes, quotes and values in place of
// text. One the helper failed on keeps its text, cut to the agent's excerpt
// size, so a helper outage costs the saving and not the read.
func (r *agentRetriever) distillDocuments(ctx context.Context, question string, fields []ai.SurveyField, docs []ai.DocumentContent) []ai.DocumentContent {
	inputs := make([]ai.DistillDoc, 0, len(docs))
	for _, doc := range docs {
		inputs = append(inputs, ai.DistillDoc{
			ID:            doc.ID,
			Title:         doc.Title,
			DocumentDate:  doc.DocumentDate,
			DocumentType:  doc.DocumentType,
			Correspondent: doc.Correspondent,
			Fields:        doc.Fields,
			Text:          doc.Text,
			Excerpted:     doc.Excerpted,
		})
	}
	rows, _ := r.distillAll(ctx, question, fields, inputs, nil)

	out := make([]ai.DocumentContent, 0, len(docs))
	for _, doc := range docs {
		row, ok := rows[doc.ID]
		if !ok {
			if len(doc.Text) > focusExcerptBytes {
				text, omitted := excerptDocument(doc.ID, doc.Text, question, r.focusRanker(ctx), focusExcerptBytes)
				doc.Text = text
				doc.Excerpted = true
				doc.PassagesOmitted = omitted
			}
			out = append(out, doc)
			continue
		}
		doc.Text = ""
		doc.Excerpted = false
		doc.PassagesOmitted = 0
		doc.FocusUsed = ""
		doc.Distilled = true
		doc.Relevant = row.Relevant
		doc.Notes = row.Notes
		doc.Quotes = row.Quotes
		doc.Values = row.Values
		out = append(out, doc)
	}
	return out
}

// distillRun is one distillAll as its calls fill it in.
type distillRun struct {
	r        *agentRetriever
	question string
	fields   []ai.SurveyField
	progress func(done int)

	mu    sync.Mutex
	rows  map[string]ai.DistillRow
	usage ai.Usage
	done  int
	// skipped are the documents a call answered without.
	skipped []ai.DistillDoc
	failed  bool
}

// distillAll returns the rows by document id and the summed usage. Failed
// batches are logged and their documents are simply absent from the result. A
// document the helper left out of an answer it did give is asked for once more,
// in a smaller batch.
func (r *agentRetriever) distillAll(ctx context.Context, question string, fields []ai.SurveyField, docs []ai.DistillDoc, progress func(done int)) (map[string]ai.DistillRow, ai.Usage) {
	batches := packDistillBatches(docs, helperBatchBytes, helperBatchDocs)
	run := &distillRun{r: r, question: question, fields: fields, progress: progress, rows: make(map[string]ai.DistillRow, len(docs))}
	run.pass(ctx, batches, false)

	if left := run.skipped; len(left) > 0 && ctx.Err() == nil {
		r.app.Logger().Warn("deep search helper skipped documents; asking again", "documents", len(left))
		run.failed = false
		run.pass(ctx, packDistillBatches(left, helperBatchBytes, helperRetryDocs), true)
		if progress != nil && run.done < len(docs) {
			progress(len(docs))
		}
	}

	r.app.Logger().Info("deep search helper run",
		"documents", len(docs),
		"batches", len(batches),
		"rows", len(run.rows),
		"prompt_tokens", run.usage.Prompt,
		"cached_tokens", run.usage.Cached,
		"completion_tokens", run.usage.Completion,
	)
	return run.rows, run.usage
}

// pass sends the batches, helperConcurrency at a time. A retry starts no
// further call once one has failed: a helper that is down costs each call its
// whole timeout.
func (run *distillRun) pass(ctx context.Context, batches [][]ai.DistillDoc, retry bool) {
	var wg sync.WaitGroup
	defer wg.Wait()
	sem := make(chan struct{}, helperConcurrency)
	for _, batch := range batches {
		sem <- struct{}{}
		if ctx.Err() != nil || (retry && run.hasFailed()) {
			return
		}
		wg.Go(func() {
			defer func() { <-sem }()
			result, err := run.r.helper.Distill(ctx, ai.DistillRequest{Question: run.question, Fields: run.fields, Docs: batch})
			run.add(batch, result, err, retry)
		})
	}
}

func (run *distillRun) hasFailed() bool {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.failed
}

func (run *distillRun) add(batch []ai.DistillDoc, result ai.DistillResult, err error, retry bool) {
	run.mu.Lock()
	defer run.mu.Unlock()
	run.usage.Add(result.Usage)
	run.done += len(batch)
	if err != nil {
		run.failed = true
		run.r.app.Logger().Warn("deep search helper batch failed; passing documents through",
			"documents", len(batch),
			slog.Any("error", err),
		)
	} else {
		for _, row := range result.Rows {
			run.rows[row.ID] = row
		}
		for _, doc := range batch {
			if _, ok := run.rows[doc.ID]; !ok && !retry {
				run.skipped = append(run.skipped, doc)
				run.done--
			}
		}
	}
	if run.progress != nil {
		run.progress(run.done)
	}
}

// packDistillBatches keeps each call under budgetBytes and maxDocs; a single
// document over the budget travels alone. Order is preserved so batches are
// deterministic.
func packDistillBatches(docs []ai.DistillDoc, budgetBytes, maxDocs int) [][]ai.DistillDoc {
	var batches [][]ai.DistillDoc
	var current []ai.DistillDoc
	size := 0
	for _, doc := range docs {
		n := len(doc.Text)
		if len(current) > 0 && (size+n > budgetBytes || len(current) >= maxDocs) {
			batches = append(batches, current)
			current = nil
			size = 0
		}
		current = append(current, doc)
		size += n
	}
	if len(current) > 0 {
		batches = append(batches, current)
	}
	return batches
}

func numberField(f ai.SurveyField) bool {
	return strings.EqualFold(strings.TrimSpace(f.Type), "number")
}
