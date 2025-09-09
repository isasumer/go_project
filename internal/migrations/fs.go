package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

func GetFS() embed.FS {
	return FS
}
