// /home/krylon/go/src/github.com/blicero/spiderpig/database/qinit.go
// -*- mode: go; coding: utf-8; -*-
// Created on 03. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-04 15:31:35 krylon>

package database

var qinit = []string{
	`
CREATE TABLE page (
    id INTEGER PRIMARY KEY,
    addr TEXT UNIQUE NOT NULL,
    timestamp INTEGER,
    expires INTEGER,
    body BLOB
) STRICT
`,
	"CREATE INDEX page_body_idx ON page (body IS NULL)",
	`
CREATE TABLE link (
    id INTEGER PRIMARY KEY,
    src INTEGER NOT NULL,
    dst INTEGER NOT NULL,
    txt TEXT NOT NULL,
    FOREIGN KEY (src) REFERENCES page (id)
        ON UPDATE RESTRICT
        ON DELETE CASCADE,
    FOREIGN KEY (dst) REFERENCES page (id)
        ON UPDATE RESTRICT
        ON DELETE CASCADE
) STRICT
`,
	"CREATE INDEX lnk_src_idx ON link (src)",
	"CREATE INDEX lnk_dst_idx ON link (dst)",
}
