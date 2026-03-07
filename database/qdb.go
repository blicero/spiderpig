// /home/krylon/go/src/github.com/blicero/spiderpig/database/qdb.go
// -*- mode: go; coding: utf-8; -*-
// Created on 03. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-04 15:32:31 krylon>

package database

import "github.com/blicero/spiderpig/database/query"

var qdb = map[query.ID]string{
	query.PageAdd: `
INSERT INTO page (addr)
          VALUES (   ?)
RETURNING id
`,
	query.PageGetByID: `
SELECT
    addr,
    COALESCE(timestamp, 0),
    COALESCE(expires, 0),
    body
FROM page
WHERE id = ?
`,
	query.PageGetMissing: `
SELECT
    id,
    addr
FROM page
WHERE body IS NULL
`,
	query.PageSetBody: `
UPDATE page
SET timestamp = ?, expires = ?, body = ?
WHERE id = ?
`,
	query.PageDelete: "DELETE FROM page WHERE id = ?",
	query.PagePurge: `
UPDATE page
SET timestamp = NULL, expires = NULL, body = NULL
WHERE expires IS NOT NULL AND expires < unixepoch()
`,
	query.LinkAdd: `
INSERT INTO link (src, dst, txt)
          VALUES (  ?,   ?,   ?)
RETURNING id
`,
	query.LinkGetByID: `
SELECT
    src,
    dst,
    txt
FROM link
WHERE id = ?
`,
	query.LinkGetBySource: `
SELECT
    id,
    dst,
    txt
FROM link
WHERE src = ?
`,
	query.LinkGetByTarget: `
SELECT
    id
    src,
    txt
FROM link
WHERE dst = ?
`,
}
