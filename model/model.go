// /home/krylon/go/src/github.com/blicero/spiderpig/model/model.go
// -*- mode: go; coding: utf-8; -*-
// Created on 03. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-05 14:06:56 krylon>

// Package model provides data types used throughout the application.
package model

import (
	"net/url"
	"time"
)

// Page represents a web page.
type Page struct {
	ID        int64
	URL       *url.URL
	Timestamp time.Time
	Expires   time.Time
	Body      []byte
}

func (p *Page) Robots() *url.URL {
	var r = &url.URL{
		Scheme: p.URL.Scheme,
		Host:   p.URL.Host,
		Path:   "robots.txt",
	}

	return r
} // func (p *Page) Robots() *url.URL

// Link represents a hyperlink.
type Link struct {
	ID     int64
	Source int64
	Target int64
	Text   string
}
