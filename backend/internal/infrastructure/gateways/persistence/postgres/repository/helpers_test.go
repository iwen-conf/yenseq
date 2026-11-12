package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestIsNoRowsRecognizesRawAndNormalizedErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil"},
		{name: "sql", err: sql.ErrNoRows, want: true},
		{name: "pgx", err: pgx.ErrNoRows, want: true},
		{name: "wrapped sql", err: fmt.Errorf("lookup: %w", sql.ErrNoRows), want: true},
		{name: "wrapped pgx", err: fmt.Errorf("lookup: %w", pgx.ErrNoRows), want: true},
		{name: "unrelated", err: errors.New("connection failed")},
		{name: "same text", err: errors.New(sql.ErrNoRows.Error())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isNoRows(tc.err); got != tc.want {
				t.Fatalf("isNoRows: want %v got %v for %v", tc.want, got, tc.err)
			}
		})
	}
}
