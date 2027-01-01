package appapi

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/pocketbase/dbx"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/fulltext"
	"lemmary/backend/internal/models"
)

// maxCountIDs is the most documents a grouped count over a text query
// enumerates before the breakdown is approximate. The plain count is exact
// whatever the size: the index reports it without fetching.
const maxCountIDs = 5000

// maxCountGroups is how many groups a breakdown lists; the rest sum into Other.
const maxCountGroups = 50

// dbProvider is optional on the retriever's app, so the stubs that test search
// and read need not grow a database.
type dbProvider interface {
	DB() dbx.Builder
}

// count backs the agent's count_documents tool. Filters alone are a database
// question; query text is the index's. A grouped count over text takes the
// index's ids to the database, which is the one place the two can disagree (a
// document indexed but since deleted) and the one place a large match set is
// cut and marked approximate.
func (r *agentRetriever) count(ctx context.Context, args ai.CountArgs) (ai.CountResult, error) {
	db, ok := r.app.(dbProvider)
	if !ok {
		return ai.CountResult{}, fmt.Errorf("counting is unavailable")
	}
	groupBy := strings.ToLower(strings.TrimSpace(args.GroupBy))

	ftQuery, unresolved, err := r.resolveFilters(args.SearchArgs())
	if err != nil {
		return ai.CountResult{}, err
	}
	if len(unresolved) > 0 {
		names, err := r.closestNames(args.SearchArgs(), ftQuery)
		if err != nil {
			return ai.CountResult{}, err
		}
		return ai.CountResult{GroupBy: groupBy, Unresolved: unresolved, Hint: names}, nil
	}

	var result ai.CountResult
	if ftQuery.Text == "" {
		result, err = r.countFiltered(ctx, db.DB(), ftQuery, groupBy)
	} else {
		result, err = r.countText(ctx, db.DB(), ftQuery, groupBy)
	}
	if err != nil || (ftQuery.DateFrom == "" && ftQuery.DateTo == "") {
		return result, err
	}
	args.DateFrom, args.DateTo, args.GroupBy, args.Undated = "", "", "", true
	undated, err := r.count(ctx, args)
	result.UndatedLeftOut = undated.Count
	return result, err
}

func (r *agentRetriever) countFiltered(ctx context.Context, db dbx.Builder, ftQuery fulltext.Query, groupBy string) (ai.CountResult, error) {
	spec := r.filterSpec(ftQuery)
	spec.groupBy = groupBy
	rows, total, err := countDocuments(ctx, db, spec)
	if err != nil {
		return ai.CountResult{}, fmt.Errorf("count documents: %w", err)
	}
	result := ai.CountResult{Count: total, GroupBy: groupBy}
	if groupBy != "" {
		result.Groups, result.Other = r.nameGroups(groupBy, rows)
	}
	return result, nil
}

func (r *agentRetriever) countText(ctx context.Context, db dbx.Builder, ftQuery fulltext.Query, groupBy string) (ai.CountResult, error) {
	if r.idx == nil || !r.idx.Ready() {
		return ai.CountResult{}, fmt.Errorf("search index is not ready")
	}
	ftQuery.Relaxed = false
	copies, err := r.possibleDuplicates(ctx)
	if err != nil {
		return ai.CountResult{}, err
	}
	if ftQuery.ExcludeIDs, err = r.redundantCopies(copies, ftQuery); err != nil {
		return ai.CountResult{}, err
	}
	if groupBy == "" {
		total, err := r.idx.CountMatching(ftQuery)
		if err != nil {
			return ai.CountResult{}, fmt.Errorf("count documents: %w", err)
		}
		return ai.CountResult{Count: int(total)}, nil
	}
	ids, total, complete, err := r.idx.MatchingIDs(ftQuery, maxCountIDs)
	if err != nil {
		return ai.CountResult{}, fmt.Errorf("count documents: %w", err)
	}
	result := ai.CountResult{Count: int(total), GroupBy: groupBy, Approximate: !complete}
	if len(ids) == 0 {
		return result, nil
	}
	// The predicates are already satisfied by every id the index returned;
	// only the owner check is kept, as the boundary that holds whatever the
	// index says.
	rows, _, err := countDocuments(ctx, db, countSpec{userID: r.userID, ids: ids, groupBy: groupBy})
	if err != nil {
		return ai.CountResult{}, fmt.Errorf("count documents: %w", err)
	}
	result.Groups, result.Other = r.nameGroups(groupBy, rows)
	return result, nil
}

// filterSpec is the database's form of ftQuery's filters, within the scope.
func (r *agentRetriever) filterSpec(ftQuery fulltext.Query) countSpec {
	return countSpec{
		userID:           r.userID,
		documentTypeIDs:  ftQuery.DocumentTypeIDs,
		correspondentIDs: ftQuery.CorrespondentIDs,
		tagIDs:           ftQuery.TagIDs,
		dateFrom:         ftQuery.DateFrom,
		dateTo:           ftQuery.DateTo,
		undated:          ftQuery.Undated,
		ids:              r.scope,
		hideDuplicates:   true,
	}
}

type countSpec struct {
	userID           string
	documentTypeIDs  []string
	correspondentIDs []string
	tagIDs           []string
	dateFrom, dateTo string
	// undated keeps only documents with no document_date.
	undated bool
	// statuses, when set, keeps only documents in one of these
	// processing_status values.
	statuses []string
	groupBy  string
	// ids, when set, restricts the count to these documents.
	ids []string
	// hideDuplicates leaves out a possible duplicate whose original is counted.
	hideDuplicates bool
}

type countRow struct {
	Key   string `db:"key"`
	Count int    `db:"count"`
}

// countDocuments returns the grouped rows (one row with an empty key when not
// grouping) and the total.
//
// Dates are compared on their first ten characters: a DateField column is TEXT
// and holds both "YYYY-MM-DD" and "YYYY-MM-DD HH:MM:SS.sssZ", and an empty date
// is excluded from any range rather than sorting below every bound. Tags are a
// JSON array in a text column; json_valid guards the legacy empty string, which
// json_each would abort the whole query on.
func countDocuments(ctx context.Context, db dbx.Builder, spec countSpec) ([]countRow, int, error) {
	if db == nil {
		return nil, 0, fmt.Errorf("no database")
	}
	where, params := documentConditions(spec)

	key := `''`
	from := `documents d`
	switch spec.groupBy {
	case "document_type", "correspondent":
		fieldID := models.DocumentTypeFieldID
		if spec.groupBy == "correspondent" {
			fieldID = models.CorrespondentFieldID
		}
		// One value per (document, field), so the join keeps one row per document.
		from = `documents d LEFT JOIN ` + models.CustomFieldValuesCollection + ` g ON g.document = d.id AND g.field = '` + fieldID + `'`
		key = `COALESCE(g.option, '')`
	case "year":
		key = `substr(COALESCE(d.document_date, ''), 1, 4)`
	case "month":
		key = `substr(COALESCE(d.document_date, ''), 1, 7)`
	case "tag":
		// One row per (document, tag); a document with no tags counts
		// under the empty key so the total still adds up.
		from = `documents d LEFT JOIN json_each(CASE WHEN json_valid(d.tags) THEN d.tags ELSE '[]' END) t`
		key = `COALESCE(t.value, '')`
	case "":
	default:
		return nil, 0, fmt.Errorf("unknown group_by %q", spec.groupBy)
	}

	var rows []countRow
	total := 0
	run := func(ids []string) error {
		conds := append([]string{}, where...)
		p := dbx.Params{}
		maps.Copy(p, params)
		if ids != nil {
			conds = append(conds, `d.id IN `+inClause("id", ids, p))
		}
		sql := `SELECT ` + key + ` AS key, COUNT(*) AS count FROM ` + from
		if len(conds) > 0 {
			sql += ` WHERE ` + strings.Join(conds, " AND ")
		}
		// By position, not by name: json_each has a column called key of its
		// own, and GROUP BY key would take that array index over the alias.
		sql += ` GROUP BY 1`
		var got []countRow
		if err := db.NewQuery(sql).Bind(p).WithContext(ctx).All(&got); err != nil {
			return err
		}
		rows = append(rows, got...)
		if spec.groupBy == "tag" {
			// Documents, not (document, tag) pairs.
			countSQL := `SELECT COUNT(*) AS count FROM documents d`
			if len(conds) > 0 {
				countSQL += ` WHERE ` + strings.Join(conds, " AND ")
			}
			var n struct {
				Count int `db:"count"`
			}
			if err := db.NewQuery(countSQL).Bind(p).WithContext(ctx).One(&n); err != nil {
				return err
			}
			total += n.Count
		} else {
			for _, row := range got {
				total += row.Count
			}
		}
		return nil
	}

	if spec.ids == nil {
		if err := run(nil); err != nil {
			return nil, 0, err
		}
	} else {
		// SQLite's parameter limit is generous but not unbounded; chunk.
		const chunk = 500
		for start := 0; start < len(spec.ids); start += chunk {
			end := min(start+chunk, len(spec.ids))
			if err := run(spec.ids[start:end]); err != nil {
				return nil, 0, err
			}
		}
		rows = mergeCountRows(rows)
	}
	return rows, total, nil
}

// documentConditions is the WHERE of every filtered documents query, aliased d.
// It leaves spec.ids to the caller, who may have to split them.
func documentConditions(spec countSpec) ([]string, dbx.Params) {
	params := dbx.Params{}
	where := filterConditions("d", spec, params)
	if spec.hideDuplicates {
		where = append(where, `d.id NOT IN (SELECT c.id FROM `+reachableCopiesSQL(spec, params)+`)`)
	}
	return where, params
}

func filterConditions(alias string, spec countSpec, params dbx.Params) []string {
	where := []string{}
	if spec.userID != "" {
		where = append(where, ReadableDocumentsSQL(alias, "user"))
		params["user"] = spec.userID
	}
	if in := inClause("dt", spec.documentTypeIDs, params); in != "" {
		where = append(where, optionValueIn(alias, "dt", models.DocumentTypeFieldID, in, params))
	}
	if in := inClause("co", spec.correspondentIDs, params); in != "" {
		where = append(where, optionValueIn(alias, "co", models.CorrespondentFieldID, in, params))
	}
	if in := inClause("tg", spec.tagIDs, params); in != "" {
		where = append(where, `(json_valid(`+alias+`.tags) AND EXISTS (SELECT 1 FROM json_each(`+alias+`.tags) t WHERE t.value IN `+in+`))`)
	}
	if in := inClause("st", spec.statuses, params); in != "" {
		where = append(where, alias+`.processing_status IN `+in)
	}
	if spec.undated {
		where = append(where, `COALESCE(`+alias+`.document_date, '') = ''`)
	}
	if spec.dateFrom != "" || spec.dateTo != "" {
		where = append(where, `COALESCE(`+alias+`.document_date, '') != ''`)
		if spec.dateFrom != "" {
			where = append(where, `substr(`+alias+`.document_date, 1, 10) >= {:date_from}`)
			params["date_from"] = spec.dateFrom
		}
		if spec.dateTo != "" {
			where = append(where, `substr(`+alias+`.document_date, 1, 10) <= {:date_to}`)
			params["date_to"] = spec.dateTo
		}
	}
	return where
}

// reachableCopiesSQL is the possible duplicates, aliased c, whose original
// passes spec's filters within its ids, so that it stands for them in the
// agent's tools. A copy whose original does not is the only one there is to
// find.
func reachableCopiesSQL(spec countSpec, params dbx.Params) string {
	original := append(filterConditions("o", spec, params), `o.id = c.duplicate_of`)
	if spec.ids != nil {
		original = append(original, `o.id IN `+idListSQL("scope", spec.ids, params))
	}
	return `documents c WHERE c.duplicate_of != '' AND EXISTS (SELECT 1 FROM documents o WHERE ` + strings.Join(original, " AND ") + `)`
}

// possibleDuplicates maps each copy whose original the caller can reach to that
// original.
func (r *agentRetriever) possibleDuplicates(ctx context.Context) (map[string]string, error) {
	db, ok := r.app.(dbProvider)
	if !ok {
		return nil, nil
	}
	params := dbx.Params{}
	var rows []struct {
		Copy     string `db:"id"`
		Original string `db:"duplicate_of"`
	}
	err := db.DB().NewQuery(`SELECT c.id, c.duplicate_of FROM ` + reachableCopiesSQL(countSpec{userID: r.userID, ids: r.scope}, params)).
		Bind(params).WithContext(ctx).All(&rows)
	if err != nil {
		return nil, fmt.Errorf("look up possible duplicates: %w", err)
	}
	copies := make(map[string]string, len(rows))
	for _, row := range rows {
		copies[row.Copy] = row.Original
	}
	return copies, nil
}

// redundantCopies is the copies whose original ftQuery matches as well.
func (r *agentRetriever) redundantCopies(copies map[string]string, ftQuery fulltext.Query) ([]string, error) {
	originals := slices.Compact(slices.Sorted(maps.Values(copies)))
	matched, err := r.idx.MatchesAmong(ftQuery, originals)
	if err != nil {
		return nil, fmt.Errorf("match possible duplicates: %w", err)
	}
	found := make(map[string]struct{}, len(matched))
	for _, id := range matched {
		found[id] = struct{}{}
	}
	var redundant []string
	for id, original := range copies {
		if _, ok := found[original]; ok {
			redundant = append(redundant, id)
		}
	}
	return redundant, nil
}

// documentPage is one page of the ids spec matches, in order, and how many
// there are in all.
func documentPage(ctx context.Context, db dbx.Builder, spec countSpec, order string, limit, offset int) ([]string, int, error) {
	where, params := documentConditions(spec)
	if spec.ids != nil {
		where = append(where, `d.id IN `+idListSQL("scope", spec.ids, params))
	}
	sql := `FROM documents d`
	if len(where) > 0 {
		sql += ` WHERE ` + strings.Join(where, " AND ")
	}
	var total struct {
		Count int `db:"count"`
	}
	if err := db.NewQuery(`SELECT COUNT(*) AS count ` + sql).Bind(params).WithContext(ctx).One(&total); err != nil {
		return nil, 0, fmt.Errorf("count documents: %w", err)
	}
	var ids []string
	err := db.NewQuery(fmt.Sprintf(`SELECT d.id %s ORDER BY %s LIMIT %d OFFSET %d`, sql, order, limit, offset)).
		Bind(params).WithContext(ctx).Column(&ids)
	if err != nil {
		return nil, 0, fmt.Errorf("list documents: %w", err)
	}
	return ids, total.Count, nil
}

// filtered is the documents the filters alone match, newest first.
func (r *agentRetriever) filtered(ctx context.Context, ftQuery fulltext.Query, limit int) ([]string, int, error) {
	if !fulltext.HasDocumentFilters(ftQuery) {
		return nil, 0, fmt.Errorf("query or a filter is required")
	}
	db, ok := r.app.(dbProvider)
	if !ok {
		return nil, 0, fmt.Errorf("query is required")
	}
	order, err := mcpListOrder("date_desc")
	if err != nil {
		return nil, 0, err
	}
	return documentPage(ctx, db.DB(), r.filterSpec(ftQuery), order, limit, 0)
}

// idListSQL binds ids as one parameter, for a list past SQLite's limit on them.
func idListSQL(name string, ids []string, params dbx.Params) string {
	encoded, _ := json.Marshal(ids)
	params[name] = string(encoded)
	return `(SELECT value FROM json_each({:` + name + `}))`
}

// optionValueIn holds when the document's value for fieldID is one of the
// options in the in clause.
func optionValueIn(alias, prefix, fieldID, in string, params dbx.Params) string {
	params[prefix+"_field"] = fieldID
	return `EXISTS (SELECT 1 FROM ` + models.CustomFieldValuesCollection + ` v WHERE v.document = ` + alias + `.id AND v.field = {:` +
		prefix + `_field} AND v.option IN ` + in + `)`
}

// inClause registers the parameters under prefix. Empty for no ids.
func inClause(prefix string, ids []string, params dbx.Params) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, 0, len(ids))
	for i, id := range ids {
		name := fmt.Sprintf("%s%d", prefix, i)
		params[name] = id
		names = append(names, "{:"+name+"}")
	}
	return "(" + strings.Join(names, ", ") + ")"
}

func mergeCountRows(rows []countRow) []countRow {
	byKey := map[string]int{}
	for _, row := range rows {
		byKey[row.Key] += row.Count
	}
	out := make([]countRow, 0, len(byKey))
	for k, n := range byKey {
		out = append(out, countRow{Key: k, Count: n})
	}
	return out
}

// nameGroups folds the tail into Other. An empty key is the documents without
// the property.
func (r *agentRetriever) nameGroups(groupBy string, rows []countRow) ([]ai.CountGroup, int) {
	groups := make([]ai.CountGroup, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, ai.CountGroup{Key: r.countGroupName(groupBy, row.Key), Count: row.Count})
	}
	// Same name from two ids (a renamed tag, say) folds together.
	merged := map[string]int{}
	for _, g := range groups {
		merged[g.Key] += g.Count
	}
	groups = groups[:0]
	for k, n := range merged {
		groups = append(groups, ai.CountGroup{Key: k, Count: n})
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Count != groups[j].Count {
			return groups[i].Count > groups[j].Count
		}
		return groups[i].Key < groups[j].Key
	})
	other := 0
	if len(groups) > maxCountGroups {
		for _, g := range groups[maxCountGroups:] {
			other += g.Count
		}
		groups = groups[:maxCountGroups]
	}
	return groups, other
}

func (r *agentRetriever) countGroupName(groupBy, key string) string {
	collection, none := "", "(undated)"
	switch groupBy {
	case "document_type":
		collection, none = models.CustomFieldOptionsCollection, "(no type)"
	case "correspondent":
		collection, none = models.CustomFieldOptionsCollection, "(no correspondent)"
	case "tag":
		collection, none = "tags", "(untagged)"
	}
	if collection != "" && key != "" {
		key = strings.TrimSpace(relatedName(r.app, collection, key))
	}
	if key == "" {
		return none
	}
	return key
}
