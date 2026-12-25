package pgstorage

import (
	"context"
	_ "embed"
	"encoding/json"
)

//go:embed report.sql
var reportSQL string

func (r Resources) Report(ctx context.Context, branch, from, to string) (json.RawMessage, error) {
	var data []byte
	err := r.DB.QueryRowContext(ctx, reportSQL, branch, from, to).Scan(&data)
	return data, err
}
