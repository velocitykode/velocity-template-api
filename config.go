package main

import (
	"time"

	"go.vel.build/velocity/config"
)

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

	// WebProxies are the address ranges of your load balancer, such as
	// 10.0.1.0/24 (WEB_PROXIES). Only a request from one of them may name the
	// visitor's address in X-Forwarded-For.
	WebProxies []string `env:"WEB_PROXIES" default:""`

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

	// LogLevel is the lowest level written: debug, info, warn or error, and
	// LogFormat the form of each line: text or json (LOG_LEVEL, LOG_FORMAT).
	LogLevel  string `env:"LOG_LEVEL" default:"info"`
	LogFormat string `env:"LOG_FORMAT" default:"text"`
	// LogStack lists where lines go: stdout, stderr or file, and LogFile is
	// the file (LOG_STACK, LOG_FILE).
	LogStack []string `env:"LOG_STACK" default:"stdout"`
	LogFile  string   `env:"LOG_FILE" default:"app.log"`

	// TraceEndpoint is the OTLP/HTTP address traces go to, such as
	// http://collector:4318; empty sends none. TraceHeaders are sent along, as
	// key=value pairs with commas between (TRACE_ENDPOINT, TRACE_HEADERS).
	TraceEndpoint string        `env:"TRACE_ENDPOINT" default:""`
	TraceHeaders  config.Secret `env:"TRACE_HEADERS" default:""`
	// TraceSend lists the traces sent: errors, slow or all. TraceSlow is when
	// one counts as slow, and TraceRate the most sent a second, 0 for no cap
	// (TRACE_SEND, TRACE_SLOW, TRACE_RATE).
	TraceSend []string      `env:"TRACE_SEND" default:"errors"`
	TraceSlow time.Duration `env:"TRACE_SLOW" default:"1s"`
	TraceRate int           `env:"TRACE_RATE" default:"10"`
}
