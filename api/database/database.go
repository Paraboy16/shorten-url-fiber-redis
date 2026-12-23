// Package database stores links and rate limit counters in Redis.
//
// Every operation that touches a key more than once is a Lua script, so it runs
// atomically: two requests can't claim the same alias, and a crash can't leave
// a link or a counter behind without its expiry.
package database

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrNotFound = errors.New("short link not found")
	ErrTaken    = errors.New("short link already in use")
)

type Link struct {
	URL       string
	Clicks    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

type Store struct {
	rdb *redis.Client
}

// New returns a Store with one connection pool, shared by all requests.
func New(addr, password string) *Store {
	return &Store{rdb: redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})}
}

func (s *Store) Ping(ctx context.Context) error { return s.rdb.Ping(ctx).Err() }

func (s *Store) Close() error { return s.rdb.Close() }

func linkKey(short string) string { return "link:" + short }

func rateKey(ip string) string { return "rate:" + ip }

var createScript = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then return 0 end
redis.call('HSET', KEYS[1], 'url', ARGV[1], 'clicks', 0, 'created_at', ARGV[2])
redis.call('EXPIRE', KEYS[1], ARGV[3])
return 1`)

// CreateLink saves a link, or returns ErrTaken if the short code is in use.
func (s *Store) CreateLink(ctx context.Context, short, url string, ttl time.Duration) error {
	created, err := createScript.Run(ctx, s.rdb, []string{linkKey(short)},
		url, time.Now().Unix(), int64(ttl.Seconds())).Int()
	if err != nil {
		return err
	}
	if created == 0 {
		return ErrTaken
	}
	return nil
}

var visitScript = redis.NewScript(`
local url = redis.call('HGET', KEYS[1], 'url')
if url then redis.call('HINCRBY', KEYS[1], 'clicks', 1) end
return url`)

// Visit returns the destination of a short link and counts the click.
func (s *Store) Visit(ctx context.Context, short string) (string, error) {
	url, err := visitScript.Run(ctx, s.rdb, []string{linkKey(short)}).Text()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}
	return url, err
}

// GetLink returns a link's details without counting a click.
func (s *Store) GetLink(ctx context.Context, short string) (Link, error) {
	pipe := s.rdb.TxPipeline()
	fields := pipe.HGetAll(ctx, linkKey(short))
	ttl := pipe.TTL(ctx, linkKey(short))
	if _, err := pipe.Exec(ctx); err != nil {
		return Link{}, err
	}
	values := fields.Val()
	if len(values) == 0 {
		return Link{}, ErrNotFound
	}

	clicks, err := strconv.ParseInt(values["clicks"], 10, 64)
	if err != nil {
		return Link{}, err
	}
	created, err := strconv.ParseInt(values["created_at"], 10, 64)
	if err != nil {
		return Link{}, err
	}
	return Link{
		URL:       values["url"],
		Clicks:    clicks,
		CreatedAt: time.Unix(created, 0).UTC(),
		ExpiresAt: time.Now().Add(ttl.Val()).UTC().Truncate(time.Second),
	}, nil
}

type Quota struct {
	Allowed   bool
	Remaining int
	ResetIn   time.Duration
}

var quotaScript = redis.NewScript(`
local used = redis.call('INCR', KEYS[1])
if used == 1 then redis.call('EXPIRE', KEYS[1], ARGV[1]) end
return {used, redis.call('TTL', KEYS[1])}`)

// TakeQuota uses up one request from the IP's allowance for the current window.
func (s *Store) TakeQuota(ctx context.Context, ip string, limit int, window time.Duration) (Quota, error) {
	result, err := quotaScript.Run(ctx, s.rdb, []string{rateKey(ip)}, int64(window.Seconds())).Int64Slice()
	if err != nil {
		return Quota{}, err
	}
	used := int(result[0])
	return Quota{
		Allowed:   used <= limit,
		Remaining: max(limit-used, 0),
		ResetIn:   time.Duration(result[1]) * time.Second,
	}, nil
}
