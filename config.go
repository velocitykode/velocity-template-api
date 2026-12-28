package main

import "go.vel.build/velocity/config"

// Config is the app's settings, read from the environment and .env. The
// framework reads the fields it knows by name, such as DBURL and CacheDriver.
type Config struct {
	// Name is the app's name (APP_NAME).
	Name string `env:"APP_NAME" default:"Velocity"`
	// AppKey seals links to files (APP_KEY). go run . key generate writes one
	// to .env, and the first run in a source checkout writes one when it is
	// missing. A new key ends every link.
	AppKey config.Secret `env:"APP_KEY"`

	// DBURL is the database, such as sqlite://database/app.db or
	// postgres://user@127.0.0.1:5432/app?sslmode=disable (DB_URL).
	DBURL config.Secret `env:"DB_URL"`

	// WebAddr is the address the server listens on (APP_ADDR).
	WebAddr string `env:"APP_ADDR" default:":4000"`

	// CacheDriver and StorageDriver pick the drivers drivers.go links
	// (CACHE_DRIVER, STORAGE_DRIVER).
	CacheDriver   string `env:"CACHE_DRIVER"`
	StorageDriver string `env:"STORAGE_DRIVER"`

	// CacheURL is the redis server for CACHE_DRIVER=redis, such as
	// rediss://app:secret@cache.example.com:6379 (CACHE_URL).
	CacheURL config.Secret `env:"CACHE_URL" default:""`

	// StorageBucket is the private S3 bucket for STORAGE_DRIVER=s3, and
	// StorageRegion its AWS Region (STORAGE_BUCKET, STORAGE_REGION). The AWS
	// SDK finds the credentials.
	StorageBucket string `env:"STORAGE_BUCKET" default:""`
	StorageRegion string `env:"STORAGE_REGION" default:""`
}
