package backup

import "context"

type DatabaseInfo struct {
	Path        string
	DisplayPath string
	SizeBytes   int64
	DriverName  string
}

type Contract interface {
	Info(context.Context) (*DatabaseInfo, error)
	Snapshot(context.Context, string) error
}

type Engine interface {
	Contract
}
