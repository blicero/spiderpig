// /home/krylon/go/src/github.com/blicero/spiderpig/crawler/cache/cache.go
// -*- mode: go; coding: utf-8; -*-
// Created on 05. 03. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-03-06 17:14:47 krylon>

// Package cache provides a cache for the Crawler.
package cache

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/url"
	"sync"

	"github.com/blicero/spiderpig/common"
	"github.com/blicero/spiderpig/logdomain"
	"github.com/temoto/robotstxt"
	"go.etcd.io/bbolt"
)

const filePerm = 0644

var once sync.Once

// Cache stores mainly web pages and robots.txt files.
type Cache struct {
	log       *log.Logger
	lock      sync.RWMutex
	db        *bbolt.DB
	roboCache map[string]*robotstxt.RobotsData
	client    http.Client
}

// Open creates a connection to the cache.
func Open() (*Cache, error) {
	var (
		err error
		c   = new(Cache)
		opt = &bbolt.Options{FreelistType: bbolt.FreelistMapType}
	)

	if c.log, err = common.GetLogger(logdomain.Cache); err != nil {
		return nil, err
	} else if c.db, err = bbolt.Open(common.CachePath, filePerm, opt); err != nil {
		c.log.Printf("[CRITICAL] Failed to open cache at %s: %s\n",
			common.CachePath,
			err.Error())
	}

	c.roboCache = make(map[string]*robotstxt.RobotsData, 32)

	return c, nil
} // func Open() (*Cache, error)

// GetRobots returns the Robots.txt handler for the given Page.
func (c *Cache) GetRobots(u *url.URL) (*robotstxt.RobotsData, error) {
	var (
		err  error
		ru   url.URL
		res  *http.Response
		robo *robotstxt.RobotsData
		raw  []byte
		buf  bytes.Buffer
		ok   bool
	)

	ru = *u
	ru.Path = "/robots.txt"

	c.lock.RLock()
	if robo, ok = c.roboCache[ru.String()]; ok {
		c.lock.RUnlock()
		return robo, nil
	}
	c.lock.RUnlock()

	if err = c.db.View(func(tx *bbolt.Tx) error {
		var (
			ex         error
			bucket     *bbolt.Bucket
			key        []byte
			bucketName = []byte("robots")
		)

		if bucket, ex = tx.Bucket(bucketName); ex != nil {
			return ex
		} else if bucket == nil {
			return nil
		}

		key = []byte(ru.Host)

		raw = bucket.Get(key)
		return nil
	}); err != nil {
		c.log.Printf("[ERROR] Error looking up %s in cache: %s\n",
			ru,
			err.Error())
		return nil, err
	}

	if raw == nil {
		goto FETCH
	}

	if robo, err = robotstxt.FromBytes(raw); err != nil {
		c.log.Printf("[ERROR] Failed to parse %s: %s\n",
			ru,
			err.Error())
		return nil, err
	}

	c.lock.Lock()
	c.roboCache[ru.String()] = robo
	c.lock.Unlock()

	return robo, nil

FETCH:
	if res, err = c.client.Get(ru.String()); err != nil {
		c.log.Printf("[ERROR] Failed to fetch %s: %s\n",
			ru,
			err.Error())
		return nil, err
	}

	defer res.Body.Close() // nolint: errcheck

	if _, err = io.Copy(&buf, res.Body); err != nil {
		c.log.Printf("[ERROR] Failed to read response Body for %s: %s\n",
			ru,
			err.Error())
		return nil, err
	} else if robo, err = robotstxt.FromBytes(buf.Bytes()); err != nil {
		c.log.Printf("[ERROR] Failed to parse %s: %s\n",
			ru,
			err.Error())
		return nil, err
	}

	c.lock.Lock()
	c.roboCache[ru.String()] = robo
	c.lock.Unlock()

	if err = c.db.Update(func(tx *bbolt.Tx) error {
		var (
			ex         error
			bucket     *bbolt.Bucket
			key, val   []byte
			bucketName = []byte("robots")
		)

		if bucket, ex = tx.CreateBucketIfNotExists(bucketName); ex != nil {
			c.log.Printf("[ERROR] Failed to create/get bucket %s: %s\n",
				bucketName,
				err.Error())
			return ex
		}

		key = []byte(ru.Host)
		val = buf.Bytes()

		if ex = bucket.Put(key, val); ex != nil {
			c.log.Printf("[ERROR] Failed to store content of %s in cache: %s\n",
				ru,
				err.Error())
			return ex
		}

		return nil
	}); err != nil {
		c.log.Printf("[ERROR] Failed to store content of %s in cache: %s\n",
			ru,
			err.Error())
		return nil, err
	}

	return robo, nil
} // func (c *Cache) GetRobots(u *url.URL) (*robotstxt.RobotsData, error)

func (c *Cache) GetPage(u *url.URL) ([]byte, error) {
	var (
		err        error
		body, key  []byte
		bucketName = []byte("page")
	)

	key = []byte(u.String())

	if err = c.db.View(func(tx *bbolt.Tx) error {
		var (
			ex     error
			bucket *bbolt.Bucket
		)

		if bucket, ex = tx.CreateBucketIfNotExists(bucketName); ex != nil {
		}
	}); err != nil {
	}
} // func (c *Cache) GetPage(u *url.URL) ([]byte, error)
