// Package migrations содержит SQL, встроенный в бинарный файл мигратора.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
