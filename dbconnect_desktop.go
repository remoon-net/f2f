//go:build !android

package main

import "ganigeorgiev.com/pocketbase/pocketbase/core"

func newDBConnect() core.DBConnectFunc { return nil }
