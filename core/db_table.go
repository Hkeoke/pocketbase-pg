package core

import (
	"database/sql"
	"fmt"

	"github.com/pocketbase/dbx"
)

// TableColumns returns all column names of a single table by its name.
func (app *BaseApp) TableColumns(tableName string) ([]string, error) {
	columns := []string{}

	err := app.ConcurrentDB().NewQuery(
		"SELECT column_name FROM information_schema.columns WHERE table_name = {:tableName} AND table_schema = 'public' ORDER BY ordinal_position").
		Bind(dbx.Params{"tableName": tableName}).
		Column(&columns)

	return columns, err
}

type TableInfoRow struct {
	// the `db:"pk"` tag has special semantic so we cannot rename
	// the original field without specifying a custom mapper
	PK int

	Index        int            `db:"cid"`
	Name         string         `db:"name"`
	Type         string         `db:"type"`
	NotNull      bool           `db:"notnull"`
	DefaultValue sql.NullString `db:"dflt_value"`
}

// TableInfo returns the table info for the specified table.
// Adapted from SQLite's PRAGMA_TABLE_INFO to use PostgreSQL's information_schema.
func (app *BaseApp) TableInfo(tableName string) ([]*TableInfoRow, error) {
	info := []*TableInfoRow{}

	err := app.ConcurrentDB().NewQuery(`
		SELECT
			ordinal_position - 1 AS cid,
			column_name AS name,
			UPPER(data_type) AS type,
			CASE WHEN is_nullable = 'NO' THEN true ELSE false END AS notnull,
			column_default AS dflt_value,
			CASE WHEN (
				SELECT COUNT(*) FROM information_schema.table_constraints tc
				JOIN information_schema.key_column_usage kcu ON tc.constraint_name = kcu.constraint_name
				WHERE tc.table_name = c.table_name AND tc.constraint_type = 'PRIMARY KEY'
				AND kcu.column_name = c.column_name AND tc.table_schema = 'public'
			) > 0 THEN 1 ELSE 0 END AS pk
		FROM information_schema.columns c
		WHERE c.table_name = {:tableName} AND c.table_schema = 'public'
		ORDER BY ordinal_position
	`).
		Bind(dbx.Params{"tableName": tableName}).
		All(&info)
	if err != nil {
		return nil, err
	}

	if len(info) == 0 {
		return nil, fmt.Errorf("empty table info probably due to invalid or missing table %s", tableName)
	}

	return info, nil
}

// TableIndexes returns a name grouped map with all non empty index of the specified table.
//
// Note: This method doesn't return an error on nonexisting table.
func (app *BaseApp) TableIndexes(tableName string) (map[string]string, error) {
	indexes := []struct {
		Name string
		Sql  string
	}{}

	err := app.ConcurrentDB().NewQuery(`
		SELECT
			i.relname AS name,
			pg_get_indexdef(i.oid) AS sql
		FROM pg_class t
		JOIN pg_index ix ON t.oid = ix.indrelid
		JOIN pg_class i ON i.oid = ix.indexrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace
		WHERE t.relname = {:tableName}
		AND n.nspname = 'public'
		AND NOT ix.indisprimary
	`).
		Bind(dbx.Params{"tableName": tableName}).
		All(&indexes)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(indexes))

	for _, idx := range indexes {
		result[idx.Name] = idx.Sql
	}

	return result, nil
}

// DeleteTable drops the specified table.
//
// This method is a no-op if a table with the provided name doesn't exist.
//
// NB! Be aware that this method is vulnerable to SQL injection and the
// "dangerousTableName" argument must come only from trusted input!
func (app *BaseApp) DeleteTable(dangerousTableName string) error {
	_, err := app.NonconcurrentDB().NewQuery(fmt.Sprintf(
		"DROP TABLE IF EXISTS {{%s}} CASCADE",
		dangerousTableName,
	)).Execute()

	return err
}

// HasTable checks if a table (or view) with the provided name exists (case insensitive).
// in the data.db.
func (app *BaseApp) HasTable(tableName string) bool {
	return app.hasTable(app.ConcurrentDB(), tableName)
}

// AuxHasTable checks if a table (or view) with the provided name exists (case insensitive)
// in the auxiliary.db.
func (app *BaseApp) AuxHasTable(tableName string) bool {
	return app.hasTable(app.AuxConcurrentDB(), tableName)
}

func (app *BaseApp) hasTable(db dbx.Builder, tableName string) bool {
	var exists int

	err := db.NewQuery(`
		SELECT 1 FROM information_schema.tables
		WHERE (table_type = 'BASE TABLE' OR table_type = 'VIEW')
		AND LOWER(table_name) = LOWER({:tableName})
		AND table_schema = 'public'
		LIMIT 1
	`).
		Bind(dbx.Params{"tableName": tableName}).
		Row(&exists)

	return err == nil && exists > 0
}

// Vacuum executes VACUUM on the data database in order to reclaim unused disk space.
func (app *BaseApp) Vacuum() error {
	return app.vacuum(app.NonconcurrentDB())
}

// AuxVacuum executes VACUUM on the auxiliary database in order to reclaim unused auxiliary db disk space.
func (app *BaseApp) AuxVacuum() error {
	return app.vacuum(app.AuxNonconcurrentDB())
}

func (app *BaseApp) vacuum(db dbx.Builder) error {
	// Note: PostgreSQL VACUUM cannot run inside a transaction.
	// For now we attempt it but silently ignore errors if inside a transaction.
	_, err := db.NewQuery("VACUUM").Execute()
	return err
}
