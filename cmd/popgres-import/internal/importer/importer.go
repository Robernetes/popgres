// Package importer copies the collections and the data of a PocketBase
// SQLite pb_data directory into a popgres (Postgres) app.
//
// It is the only popgres package allowed to depend on a SQLite driver.
package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Robernetes/popgres/core"
	"github.com/Robernetes/popgres/tools/dbutils"
	"github.com/Robernetes/popgres/tools/search"
	"github.com/Robernetes/popgres/tools/types"
	"github.com/pocketbase/dbx"
	validation "github.com/pocketbase/ozzo-validation/v4"
	_ "modernc.org/sqlite"
)

// Options defines the import options.
type Options struct {
	// SkipLogs skips the import of the auxiliary.db request logs.
	SkipLogs bool

	// Force allows importing into a database that already has non-system collections.
	Force bool
}

// Report describes the result of an import.
type Report struct {
	// Collections lists the names of the imported collections.
	Collections []string

	// Records holds the number of imported records per collection name.
	Records map[string]int

	// FailedViews holds the view collections that couldn't be created
	// (usually because their query is not valid Postgres SQL) and their errors.
	FailedViews map[string]error

	// Params is the number of imported _params rows.
	Params int

	// Logs is the number of imported _logs rows.
	Logs int

	// FailedIndexes holds the collection indexes that couldn't be created in
	// Postgres (eg. SQLite specific expressions) and were removed from the collections.
	FailedIndexes map[string][]string

	// FailedRules holds the collection API rules that fail to execute in
	// Postgres (eg. comparisons of incompatible types) and need manual changes.
	FailedRules map[string][]string

	// APIOnlyRules holds the collection API rules that can't be translated
	// to the Postgres RLS policies (they are still enforced by the API).
	APIOnlyRules map[string][]string

	// Storage describes where the records files are.
	Storage string
}

// String returns a human readable summary of the report.
func (r *Report) String() string {
	var b strings.Builder

	fmt.Fprintf(&b, "collections: %d\n", len(r.Collections))
	for _, name := range r.Collections {
		if n, ok := r.Records[name]; ok {
			fmt.Fprintf(&b, "  %-24s %d records\n", name, n)
		} else {
			fmt.Fprintf(&b, "  %-24s view\n", name)
		}
	}
	fmt.Fprintf(&b, "params: %d\n", r.Params)
	fmt.Fprintf(&b, "logs: %d\n", r.Logs)
	if r.Storage != "" {
		fmt.Fprintf(&b, "files: %s\n", r.Storage)
	}
	if len(r.FailedViews) > 0 {
		fmt.Fprintf(&b, "views that need to be adapted manually: %d\n", len(r.FailedViews))
		for _, name := range sortedKeys(r.FailedViews) {
			fmt.Fprintf(&b, "  %s: %v\n", name, r.FailedViews[name])
		}
	}
	writeList(&b, "indexes that could not be created (removed, recreate them manually)", r.FailedIndexes)
	writeList(&b, "API rules that fail in Postgres (fix them manually)", r.FailedRules)
	writeList(&b, "API rules enforced only by the API (not translatable to RLS policies)", r.APIOnlyRules)

	return b.String()
}

// HasManualChanges reports whether the import found anything that needs manual changes.
func (r *Report) HasManualChanges() bool {
	return len(r.FailedViews) > 0 || len(r.FailedIndexes) > 0 || len(r.FailedRules) > 0
}

func writeList(b *strings.Builder, title string, items map[string][]string) {
	if len(items) == 0 {
		return
	}

	total := 0
	for _, list := range items {
		total += len(list)
	}

	fmt.Fprintf(b, "%s: %d\n", title, total)
	for _, name := range sortedKeys(items) {
		for _, item := range items[name] {
			fmt.Fprintf(b, "  %s: %s\n", name, item)
		}
	}
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// filesDeleteHookId is the id of the core hook that removes
// the storage files of the deleted collections and records.
const filesDeleteHookId = "__pbFilesManagerDelete__"

// Import copies the collections, records, settings and (optionally) the logs
// of the PocketBase pb_data directory into the provided bootstrapped popgres app.
//
// The storage files are not copied (see [CopyStorage]).
//
// The app must be used only for the import, because the automatic removal
// of the files of its deleted models is disabled.
func Import(app core.App, pbDataDir string, opts Options) (*Report, error) {
	report := &Report{
		Records:       map[string]int{},
		FailedViews:   map[string]error{},
		FailedIndexes: map[string][]string{},
		FailedRules:   map[string][]string{},
		APIOnlyRules:  map[string][]string{},
	}

	// The replaced collections keep their id, so the files of the deleted ones are
	// also the files of the imported ones. With S3 they are the original PocketBase
	// files, and with the local storage the removal (in the background)
	// could delete the files copied by CopyStorage.
	app.OnModelAfterDeleteSuccess().Unbind(filesDeleteHookId)

	src, err := openSQLite(filepath.Join(pbDataDir, "data.db"))
	if err != nil {
		return nil, err
	}
	defer src.Close()

	if !opts.Force {
		existing, err := app.FindAllCollections()
		if err != nil {
			return nil, err
		}
		for _, c := range existing {
			if !c.System && c.Name != "users" {
				return nil, fmt.Errorf("the target database already has the non-system collection %q (use the force option to import anyway)", c.Name)
			}
		}
	}

	collections, err := readCollections(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read the source collections: %w", err)
	}

	if err := importCollections(app, collections, report); err != nil {
		return nil, err
	}

	err = app.RunInTransaction(func(txApp core.App) error {
		for _, c := range collections {
			if c.isView() {
				continue
			}

			target, err := txApp.FindCollectionByNameOrId(c.id)
			if err != nil {
				return err
			}

			// the system collections are not replaced, so their existing
			// records are deleted to make a repeated import idempotent
			if opts.Force {
				if _, err := txApp.DB().Delete(target.Name, nil).Execute(); err != nil {
					return fmt.Errorf("failed to delete the existing %q records: %w", target.Name, err)
				}
			}

			total, err := importRecords(txApp, src, target)
			if err != nil {
				return fmt.Errorf("failed to import the %q records: %w", target.Name, err)
			}
			report.Records[target.Name] = total
		}

		report.Params, err = importParams(txApp, src)

		return err
	})
	if err != nil {
		return nil, err
	}

	// reload with the imported settings
	if err := app.ReloadSettings(); err != nil {
		return nil, err
	}

	if err := checkRules(app, report); err != nil {
		return nil, err
	}

	if app.Settings().S3.Enabled {
		report.Storage = "the files are in the S3 bucket of the imported settings (nothing to copy)"
	} else if _, err := os.Stat(filepath.Join(pbDataDir, core.LocalStorageDirName)); err == nil {
		report.Storage = "local storage (copied only with the -dir option)"
	}

	if !opts.SkipLogs {
		auxPath := filepath.Join(pbDataDir, "auxiliary.db")
		if _, err := os.Stat(auxPath); err == nil {
			report.Logs, err = importLogs(app, auxPath)
			if err != nil {
				return nil, err
			}
		}
	}

	return report, nil
}

// openSQLite opens the SQLite database in read-only mode.
func openSQLite(path string) (*dbx.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("missing SQLite database %s: %w", path, err)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	// the options of a path that is not a "file:" URI are ignored by the driver
	uriPath := filepath.ToSlash(absPath)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath // eg. "C:/pb_data/data.db"
	}

	// Without a WAL or a rollback journal (the app was stopped cleanly) the database is
	// opened as immutable, so that SQLite doesn't create the -wal and -shm files
	// (it also works from a read-only file system). Otherwise the changes
	// of these files would be ignored without an error.
	query := "mode=ro"
	if !pathExists(path+"-wal") && !pathExists(path+"-journal") {
		query += "&immutable=1"
	}

	uri := url.URL{Scheme: "file", Path: uriPath, RawQuery: query}

	return dbx.Open("sqlite", uri.String())
}

// pathExists reports whether the path exists (or can't be checked).
func pathExists(path string) bool {
	_, err := os.Lstat(path)

	return !errors.Is(err, fs.ErrNotExist)
}

// sourceCollection is a raw collection row of the PocketBase _collections table.
type sourceCollection struct {
	id      string
	name    string
	created string
	updated string
	indexes string // the raw source indexes json

	// data is the collection in the import (export) format with the
	// options flattened (including the secrets, eg. the OAuth2 client secrets,
	// that are omitted when a Collection model is serialized to json).
	data map[string]any
}

func (c *sourceCollection) isView() bool {
	return c.data["type"] == core.CollectionTypeView
}

func readCollections(src *dbx.DB) ([]*sourceCollection, error) {
	rows := []dbx.NullStringMap{}
	if err := src.Select("*").From("_collections").OrderBy("rowid ASC").All(&rows); err != nil {
		return nil, err
	}

	result := make([]*sourceCollection, 0, len(rows))

	for _, row := range rows {
		data := map[string]any{}

		// the options are flattened in the export format
		if raw := row["options"].String; raw != "" {
			if err := json.Unmarshal([]byte(raw), &data); err != nil {
				return nil, fmt.Errorf("invalid options of collection %q: %w", row["name"].String, err)
			}
		}

		for _, col := range []string{"fields", "indexes"} {
			var v any
			if err := json.Unmarshal([]byte(row[col].String), &v); err != nil {
				return nil, fmt.Errorf("invalid %s of collection %q: %w", col, row["name"].String, err)
			}
			data[col] = v
		}

		for _, col := range []string{"listRule", "viewRule", "createRule", "updateRule", "deleteRule"} {
			if row[col].Valid {
				data[col] = row[col].String
			} else {
				data[col] = nil
			}
		}

		system, _ := strconv.ParseBool(row["system"].String)

		data["id"] = row["id"].String
		data["name"] = row["name"].String
		data["type"] = row["type"].String
		data["system"] = system

		result = append(result, &sourceCollection{
			id:      row["id"].String,
			name:    row["name"].String,
			created: row["created"].String,
			updated: row["updated"].String,
			indexes: row["indexes"].String,
			data:    data,
		})
	}

	return result, nil
}

func importCollections(app core.App, collections []*sourceCollection, report *Report) error {
	// replace the matching non-system collections of the target
	// (eg. the default "users" created by the system migrations) so that the
	// source fields ids and options are preserved
	// (ImportCollections would otherwise keep the existing fields with the same name)
	for _, c := range collections {
		existing, err := app.FindCollectionByNameOrId(c.id)
		if err != nil {
			existing, err = app.FindCollectionByNameOrId(c.name)
		}
		if err != nil || existing.System {
			continue
		}

		existing.IntegrityChecks(false)
		if err := app.Delete(existing); err != nil {
			return fmt.Errorf("failed to replace the existing collection %q: %w", existing.Name, err)
		}
	}

	regular := []map[string]any{}
	views := []*sourceCollection{}

	for _, c := range collections {
		if c.isView() {
			views = append(views, c)
			continue
		}

		regular = append(regular, c.data)
	}

	if len(regular) > 0 {
		if err := importWithoutFailedIndexes(app, collections, regular, report); err != nil {
			return err
		}
	}

	for _, c := range collections {
		if !c.isView() {
			report.Collections = append(report.Collections, c.name)
		}
	}

	// the views are imported one by one because their query may need manual changes
	for _, view := range views {
		if query, ok := view.data["viewQuery"].(string); ok {
			view.data["viewQuery"] = dbutils.NormalizeIdentifierQuotes(query)
		}

		if err := app.ImportCollections([]map[string]any{view.data}, false); err != nil {
			report.FailedViews[view.name] = err
			continue
		}

		report.Collections = append(report.Collections, view.name)
	}

	// restore the source creation and update dates and the indexes definitions
	// (ImportCollections saves the collections as new ones and normalizes the indexes)
	for _, c := range collections {
		params := dbx.Params{}
		if c.indexes != "" && json.Valid([]byte(c.indexes)) {
			params["indexes"] = c.indexes
		}
		for col, value := range map[string]string{"created": c.created, "updated": c.updated} {
			if dt, _ := types.ParseDateTime(value); !dt.IsZero() {
				params[col] = dt.String()
			}
		}
		if c.isView() && report.FailedViews[c.name] == nil {
			fields, err := viewFieldsWithSourceIds(app, c)
			if err != nil {
				return err
			}
			if fields != "" {
				params["fields"] = fields
			}
		}
		if len(params) == 0 {
			continue
		}

		_, err := app.DB().Update("_collections", params, dbx.HashExp{"id": c.id}).Execute()
		if err != nil {
			return fmt.Errorf("failed to restore the %q collection dates: %w", c.name, err)
		}
	}

	if err := reorderCollections(app, collections); err != nil {
		return fmt.Errorf("failed to reorder the collections: %w", err)
	}

	return app.ReloadCachedCollections()
}

var failedCollectionRegex = regexp.MustCompile(`failed to save collection "([^"]+)"`)

// importWithoutFailedIndexes imports the regular collections and, if an index
// can't be created in Postgres, removes it from its collection, reports it and
// tries again (the other indexes and collections are still imported).
func importWithoutFailedIndexes(app core.App, collections []*sourceCollection, regular []map[string]any, report *Report) error {
	for attempt := 0; ; attempt++ {
		importErr := app.ImportCollections(regular, false)
		if importErr == nil {
			return nil
		}

		name, failed := failedIndexes(importErr)
		if name == "" || len(failed) == 0 || attempt > 100 {
			return fmt.Errorf("failed to import the collections: %w", importErr)
		}

		var source *sourceCollection
		for _, c := range collections {
			if c.name == name {
				source = c
				break
			}
		}
		if source == nil {
			return fmt.Errorf("failed to import the collections: %w", importErr)
		}

		indexes, _ := source.data["indexes"].([]any)

		positions := make([]int, 0, len(failed))
		for pos := range failed {
			positions = append(positions, pos)
		}
		slices.Sort(positions)

		for i := len(positions) - 1; i >= 0; i-- {
			pos := positions[i]
			if pos < 0 || pos >= len(indexes) {
				return fmt.Errorf("failed to import the collections: %w", importErr)
			}
			report.FailedIndexes[name] = append(report.FailedIndexes[name], fmt.Sprintf("%v (%s)", indexes[pos], failed[pos]))
			indexes = slices.Delete(indexes, pos, pos+1)
		}

		source.data["indexes"] = indexes

		raw, err := json.Marshal(indexes)
		if err != nil {
			return err
		}
		source.indexes = string(raw)
	}
}

// failedIndexes extracts the collection name and the failed index
// positions (with their error messages) from an ImportCollections error.
func failedIndexes(err error) (string, map[int]string) {
	match := failedCollectionRegex.FindStringSubmatch(err.Error())
	if len(match) != 2 {
		return "", nil
	}

	var verrs validation.Errors
	if !errors.As(err, &verrs) {
		return "", nil
	}

	indexErrs, ok := verrs["indexes"].(validation.Errors)
	if !ok {
		return "", nil
	}

	result := make(map[int]string, len(indexErrs))
	for key, indexErr := range indexErrs {
		pos, convErr := strconv.Atoi(key)
		if convErr != nil {
			return "", nil
		}
		result[pos] = indexErr.Error()
	}

	return match[1], result
}

// checkRules executes the API rules of the imported collections in Postgres
// (as a guest and as a record of each auth collection) and reports the ones
// that fail, as well as the ones that can't be translated to RLS policies.
func checkRules(app core.App, report *Report) error {
	collections, err := app.FindAllCollections()
	if err != nil {
		return err
	}

	var authCollections []*core.Collection
	for _, c := range collections {
		if c.IsAuth() {
			authCollections = append(authCollections, c)
		}
	}

	rlsRules := map[string]string{
		"listRule":   core.RLSRuleList,
		"viewRule":   core.RLSRuleView,
		"createRule": core.RLSRuleCreate,
		"updateRule": core.RLSRuleUpdate,
		"deleteRule": core.RLSRuleDelete,
	}

	for _, c := range collections {
		if c.System {
			continue
		}

		rules := []struct {
			name string
			rule *string
		}{
			{"listRule", c.ListRule},
			{"viewRule", c.ViewRule},
			{"createRule", c.CreateRule},
			{"updateRule", c.UpdateRule},
			{"deleteRule", c.DeleteRule},
		}

		for _, r := range rules {
			if r.rule == nil || strings.TrimSpace(*r.rule) == "" {
				continue
			}
			if c.IsView() && r.name != "listRule" && r.name != "viewRule" {
				continue
			}

			if ruleErr := executeRule(app, c, *r.rule, authCollections); ruleErr != nil {
				report.FailedRules[c.Name] = append(report.FailedRules[c.Name], r.name+": "+ruleErr.Error())
				continue
			}

			if !c.IsView() && !core.RLSRuleTranslatable(app, c, rlsRules[r.name]) {
				report.APIOnlyRules[c.Name] = append(report.APIOnlyRules[c.Name], r.name+": "+strings.Join(strings.Fields(*r.rule), " "))
			}
		}
	}

	return nil
}

// executeRule runs the rule as the filter of a query (the same as the API)
// as a guest and as a record of each auth collection.
func executeRule(app core.App, collection *core.Collection, rule string, authCollections []*core.Collection) error {
	requests := make([]*core.RequestInfo, 0, 1+len(authCollections))
	requests = append(requests, &core.RequestInfo{Context: core.RequestInfoContextDefault})
	for _, auth := range authCollections {
		record := core.NewRecord(auth)
		record.Id = "popgresimport00"
		requests = append(requests, &core.RequestInfo{Context: core.RequestInfoContextDefault, Auth: record})
	}

	for _, info := range requests {
		resolver := core.NewRecordFieldResolver(app, collection, info, true)

		expr, err := search.FilterData(rule).BuildExpr(resolver)
		if err != nil {
			return err
		}

		query := app.RecordQuery(collection).AndWhere(expr).Limit(1)
		if err := resolver.UpdateQuery(query); err != nil {
			return err
		}

		records := []*core.Record{}
		if err := query.All(&records); err != nil {
			return err
		}
	}

	return nil
}

// viewFieldsWithSourceIds returns the serialized fields of the imported view
// with the ids of the source fields with the same name
// (the view fields are regenerated from the view query with new random ids).
func viewFieldsWithSourceIds(app core.App, view *sourceCollection) (string, error) {
	target, err := app.FindCollectionByNameOrId(view.id)
	if err != nil {
		return "", fmt.Errorf("failed to load the imported view %q: %w", view.name, err)
	}

	sourceIds := map[string]string{}
	sourceFields, _ := view.data["fields"].([]any)
	for _, raw := range sourceFields {
		f, _ := raw.(map[string]any)
		name, _ := f["name"].(string)
		id, _ := f["id"].(string)
		if name != "" && id != "" {
			sourceIds[name] = id
		}
	}

	for _, f := range target.Fields {
		if id, ok := sourceIds[f.GetName()]; ok {
			f.SetId(id)
		}
	}

	raw, err := json.Marshal(target.Fields)
	if err != nil {
		return "", err
	}

	return string(raw), nil
}

// reorderCollections rewrites the _collections rows in the source rowid order.
//
// The rows of a query without ORDER BY are returned in the SQLite rowid order
// while Postgres returns them in their physical order, which is changed by the
// replaced and updated collections during the import.
func reorderCollections(app core.App, collections []*sourceCollection) error {
	ids := make([]string, len(collections))
	for i, c := range collections {
		ids[i] = c.id
	}

	rawIds, err := json.Marshal(ids)
	if err != nil {
		return err
	}

	return app.RunInTransaction(func(txApp core.App) error {
		_, err := txApp.DB().NewQuery("CREATE TEMP TABLE {{_popgres_reorder}} ON COMMIT DROP AS SELECT * FROM {{_collections}}").Execute()
		if err != nil {
			return err
		}

		_, err = txApp.DB().NewQuery("DELETE FROM {{_collections}}").Execute()
		if err != nil {
			return err
		}

		_, err = txApp.DB().NewQuery(`
			INSERT INTO {{_collections}}
			SELECT r.* FROM {{_popgres_reorder}} [[r]]
			LEFT JOIN jsonb_array_elements_text({:ids}::jsonb) WITH ORDINALITY [[o]]([[id]], [[n]]) ON [[o.id]] = [[r.id]]
			ORDER BY [[o.n]] NULLS LAST, [[r.id]]
		`).Bind(dbx.Params{"ids": string(rawIds)}).Execute()

		return err
	})
}

func importRecords(txApp core.App, src *dbx.DB, collection *core.Collection) (int, error) {
	rows := []dbx.NullStringMap{}
	if err := src.Select("*").From(collection.Name).OrderBy("rowid ASC").All(&rows); err != nil {
		return 0, err
	}

	for _, row := range rows {
		params := make(dbx.Params, len(collection.Fields))

		for _, field := range collection.Fields {
			raw, ok := row[field.GetName()]
			if !ok {
				continue // the column doesn't exist in the source table
			}

			params[field.GetName()] = convertValue(field, raw.String, raw.Valid)
		}

		if _, err := txApp.DB().Insert(collection.Name, params).Execute(); err != nil {
			return 0, err
		}
	}

	return len(rows), nil
}

// convertValue converts a SQLite column value to the equivalent Postgres one
// based on the field type.
func convertValue(field core.Field, value string, valid bool) any {
	if mv, ok := field.(core.MultiValuer); ok && mv.IsMultiple() {
		return toJSONArray(value, valid)
	}

	switch field.Type() {
	case core.FieldTypeBool:
		b, _ := strconv.ParseBool(value)
		return valid && b
	case core.FieldTypeNumber:
		f, err := strconv.ParseFloat(value, 64)
		if !valid || err != nil {
			return float64(0)
		}
		return f
	case core.FieldTypeDate, core.FieldTypeAutodate:
		dt, _ := types.ParseDateTime(value)
		if !valid || dt.IsZero() {
			return nil
		}
		return dt.String()
	case core.FieldTypeJSON:
		if !valid || value == "" {
			return nil
		}
		if json.Valid([]byte(value)) {
			return value
		}
		quoted, _ := json.Marshal(value)
		return string(quoted)
	case core.FieldTypeGeoPoint:
		if valid && json.Valid([]byte(value)) {
			return value
		}
		return `{"lon":0,"lat":0}`
	default:
		if !valid {
			return ""
		}
		return value
	}
}

// toJSONArray normalizes a single or multiple value column to a json array.
func toJSONArray(value string, valid bool) string {
	if !valid || value == "" {
		return "[]"
	}

	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err == nil {
		if _, isArray := decoded.([]any); isArray {
			return value
		}
		wrapped, _ := json.Marshal([]any{decoded})
		return string(wrapped)
	}

	wrapped, _ := json.Marshal([]string{value})
	return string(wrapped)
}

func importParams(txApp core.App, src *dbx.DB) (int, error) {
	rows := []dbx.NullStringMap{}
	if err := src.Select("*").From("_params").All(&rows); err != nil {
		return 0, err
	}

	for _, row := range rows {
		id := row["id"].String

		if _, err := txApp.DB().Delete("_params", dbx.HashExp{"id": id}).Execute(); err != nil {
			return 0, err
		}

		params := dbx.Params{"id": id}
		if row["value"].Valid {
			params["value"] = row["value"].String
		} else {
			params["value"] = nil
		}
		for _, col := range []string{"created", "updated"} {
			dt, _ := types.ParseDateTime(row[col].String)
			if dt.IsZero() {
				dt = types.NowDateTime()
			}
			params[col] = dt.String()
		}

		if _, err := txApp.DB().Insert("_params", params).Execute(); err != nil {
			return 0, err
		}
	}

	return len(rows), nil
}

func importLogs(app core.App, auxPath string) (int, error) {
	src, err := openSQLite(auxPath)
	if err != nil {
		return 0, err
	}
	defer src.Close()

	rows := []dbx.NullStringMap{}
	if err := src.Select("*").From("_logs").OrderBy("rowid ASC").All(&rows); err != nil {
		return 0, err
	}

	for _, row := range rows {
		data := row["data"].String
		if !json.Valid([]byte(data)) {
			data = "{}"
		}

		created, _ := types.ParseDateTime(row["created"].String)
		if created.IsZero() {
			return 0, errors.New("invalid log created date " + row["created"].String)
		}

		level, _ := strconv.Atoi(row["level"].String)

		// note: the already imported logs are skipped (eg. a repeated import)
		_, err := app.AuxDB().NewQuery(
			"INSERT INTO {{_logs}} ([[id]], [[level]], [[message]], [[data]], [[created]]) " +
				"VALUES ({:id}, {:level}, {:message}, {:data}, {:created}) ON CONFLICT DO NOTHING",
		).Bind(dbx.Params{
			"id":      row["id"].String,
			"level":   level,
			"message": row["message"].String,
			"data":    data,
			"created": created.String(),
		}).Execute()
		if err != nil {
			return 0, err
		}
	}

	return len(rows), nil
}

// CopyStorage copies the local storage files of the PocketBase pb_data
// directory into the popgres data directory.
//
// The existing files with the same path are replaced, so the copy can
// be repeated. The other files of the target are not changed.
func CopyStorage(pbDataDir string, popgresDataDir string) error {
	srcStorage := filepath.Join(pbDataDir, core.LocalStorageDirName)
	srcInfo, err := os.Stat(srcStorage)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // nothing to copy
	}
	if err != nil {
		return err
	}

	destStorage := filepath.Join(popgresDataDir, core.LocalStorageDirName)
	if destInfo, err := os.Stat(destStorage); err == nil && os.SameFile(srcInfo, destInfo) {
		return nil // the files are already there
	}

	return fs.WalkDir(os.DirFS(srcStorage), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		src := filepath.Join(srcStorage, filepath.FromSlash(name))
		dest := filepath.Join(destStorage, filepath.FromSlash(name))

		switch entry.Type() {
		case fs.ModeDir:
			return os.MkdirAll(dest, 0o777)
		case fs.ModeSymlink:
			target, err := os.Readlink(src)
			if err != nil {
				return err
			}
			if err := os.Remove(dest); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return os.Symlink(target, dest)
		case 0:
			return copyFile(src, dest)
		default:
			return &fs.PathError{Op: "copy", Path: src, Err: fs.ErrInvalid}
		}
	})
}

// copyFile copies a single regular file and replaces the existing one.
//
// The content is written to a temp file and renamed, so an interrupted copy
// doesn't leave an incomplete file (and dest could be a link to src).
func copyFile(src string, dest string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	temp := filepath.Join(filepath.Dir(dest), ".popgres_import.tmp")

	// leftover of an interrupted copy
	if err := os.Remove(temp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	out, err := os.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o666|info.Mode().Perm())
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(temp)
		}
	}()

	_, copyErr := io.Copy(out, in)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		return &fs.PathError{Op: "copy", Path: src, Err: err}
	}

	return os.Rename(temp, dest)
}
