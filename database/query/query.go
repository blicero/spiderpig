// /home/krylon/go/src/github.com/blicero/spiderpig/database/query/query.go
// -*- mode: go; coding: utf-8; -*-
// Created on 03. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-03 13:26:17 krylon>

// Package query provides symbolic contants to identify database operations.
package query

//go:generate stringer -type=ID

// ID signifies a specific database query.
type ID uint8

const (
	PageAdd ID = iota
	PageGetByID
	PageGetMissing
	PageUpdateBody
	PageDelete
	PagePurge
	LinkAdd
	LinkGetByID
	LinkGetBySource
	LinkGetByTarget
	LinkGetCountForTarget
)
