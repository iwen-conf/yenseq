package shared

import (
	"database/sql"
	"encoding/json"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows)
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return false
}

func decodeStringList(raw any) (entities.StringList, error) {
	switch v := raw.(type) {
	case nil:
		return nil, nil
	case []byte:
		if len(v) == 0 {
			return nil, nil
		}
		var out entities.StringList
		return out, json.Unmarshal(v, &out)
	case string:
		if v == "" {
			return nil, nil
		}
		var out entities.StringList
		return out, json.Unmarshal([]byte(v), &out)
	default:
		return nil, nil
	}
}
