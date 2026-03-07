// /home/krylon/go/src/github.com/blicero/spiderpig/logdomain/logdomain.go
// -*- mode: go; coding: utf-8; -*-
// Created on 02. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-05 13:18:05 krylon>

package logdomain

//go:generate stringer -type=ID

// ID signifies a part of the application that wants to write to the log.
type ID uint8

const (
	Crawler ID = iota
	Cache
	Database
	Scraper
)

// All returns a slice of all valid ID values.
func All() []ID {
	return []ID{
		Crawler,
		Cache,
		Database,
		Scraper,
	}
} // func All() []ID
