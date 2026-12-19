//go:build android

package main

import (
	_ "github.com/mattn/go-sqlite3"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// newDBConnect uses mattn/go-sqlite3 (cgo) on Android instead of the
// default pure-Go modernc.org/sqlite driver: modernc.org/libc v1.80.1
// issues raw stat/lstat/fstat syscalls on amd64, which Android's seccomp
// policy blocks (SIGSYS). Built with the no_default_driver tag.
func newDBConnect() core.DBConnectFunc {
	return func(dbPath string) (*dbx.DB, error) {
		pragmas := "?_busy_timeout=10000&_journal_mode=WAL&_synchronous=NORMAL&_foreign_keys=ON&_cache_size=-32000&_txlock=immediate"
		return dbx.Open("sqlite3", dbPath+pragmas)
	}
}
