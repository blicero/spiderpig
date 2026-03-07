// /home/krylon/go/src/github.com/blicero/spiderpig/crawler/crawler.go
// -*- mode: go; coding: utf-8; -*-
// Created on 03. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-06 15:24:22 krylon>

package crawler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/blicero/spiderpig/common"
	"github.com/blicero/spiderpig/crawler/cache"
	"github.com/blicero/spiderpig/logdomain"
	"github.com/blicero/spiderpig/model"
	"github.com/temoto/robotstxt"
)

var agentName = fmt.Sprintf("%s/%s", common.AppName, common.Version)

var ErrForbidden = errors.New("Forbidden due to robots.txt")

// Crawler crawls web pages. Duh.
type Crawler struct {
	log       *log.Logger
	cnt       int64
	client    *http.Client
	cache     *cache.Cache
	workerCnt atomic.Int64
	active    atomic.Bool
	PageQ     chan *model.Page
}

// New creates and returns a new Crawler
func New(cnt int64) (*Crawler, error) {
	var (
		err error
		c   = &Crawler{
			PageQ: make(chan *model.Page, cnt),
			cnt:   cnt,
		}
	)

	if c.log, err = common.GetLogger(logdomain.Crawler); err != nil {
		return nil, err
	} else if c.cache, err = cache.Open(); err != nil {
		c.log.Printf("[CRITICAL] Failed to open cache: %s\n",
			err.Error())
		return nil, err
	}

	return c, nil
} // func New() (*Crawler, error)

// Active returns the Crawler's active flag
func (c *Crawler) Active() bool {
	return c.active.Load()
} // func (c *Crawler) Active() bool

func (c *Crawler) getPage(u *url.URL) (*model.Page, error) {
	var (
		err  error
		robo *robotstxt.RobotsData
		res  *http.Response
		buf  bytes.Buffer
		page *model.Page
	)

	if robo, err = c.cache.GetRobots(u); err != nil {
		c.log.Printf("[ERROR] Failed to get/parse robots.txt: %s\n",
			err.Error())
	} else if !robo.TestAgent(u.Path, agentName) {
		return nil, ErrForbidden
	} else if res, err = c.client.Get(u.String()); err != nil {
		return nil, err
	}

	defer res.Body.Close() // nolint: errcheck

	if _, err = io.Copy(&buf, res.Body); err != nil {
		c.log.Printf("[ERROR] Failed to read HTTP response for %s: %s\n",
			err.Error())
		return nil, err
	}

	page = &model.Page{
		URL:       u,
		Timestamp: time.Now(),
		Body:      buf.Bytes(),
	}

	return page, nil
} // func (c *Crawler) getPage(u *url.URL) (*model.Page, error)
