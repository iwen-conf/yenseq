package sqlite

import (
	glebarez "github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func OpenDB(dsn string) (*gorm.DB, error) {
	return gorm.Open(glebarez.Open(dsn), &gorm.Config{})
}
