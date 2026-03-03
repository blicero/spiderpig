// /home/krylon/go/src/github.com/blicero/spiderpig/database/qdb.go
// -*- mode: go; coding: utf-8; -*-
// Created on 03. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-03 15:57:36 krylon>

package database

import "github.com/blicero/spiderpig/database/query"

var qdb = map[query.ID]string{
	query.PageAdd: `
INSERT INTO page (addr)
RETURNING id
`,
	query.PageGetByID: `
SELECT
    addr,
    timestamp,
    expires,
    body
FROM page
WHERE id = ?
`,
}
