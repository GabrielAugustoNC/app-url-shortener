package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	urlPrefix   = "url:"
	statsPrefix = "stats:"
	urlListKey  = "urls:all"
)

type URLEntry struct {
	Code      string    `json:"code"`
	LongURL   string    `json:"longUrl"`
	CreatedAt time.Time `json:"createdAt"`
	Clicks    int64     `json:"clicks"`
}

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr string) *RedisStore {
	return &RedisStore{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func (s *RedisStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *RedisStore) Save(ctx context.Context, code, longURL string) error {
	entry := URLEntry{
		Code:      code,
		LongURL:   longURL,
		CreatedAt: time.Now().UTC(),
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	pipe := s.client.Pipeline()
	pipe.Set(ctx, urlPrefix+code, data, 0)
	pipe.Set(ctx, statsPrefix+code, 0, 0)
	pipe.LPush(ctx, urlListKey, code)
	_, err = pipe.Exec(ctx)
	return err
}

func (s *RedisStore) Get(ctx context.Context, code string) (*URLEntry, error) {
	data, err := s.client.Get(ctx, urlPrefix+code).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entry URLEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, err
	}
	clicks, _ := s.client.Get(ctx, statsPrefix+code).Int64()
	entry.Clicks = clicks
	return &entry, nil
}

func (s *RedisStore) IncrClicks(ctx context.Context, code string) error {
	return s.client.Incr(ctx, statsPrefix+code).Err()
}

func (s *RedisStore) Delete(ctx context.Context, code string) error {
	pipe := s.client.Pipeline()
	pipe.Del(ctx, urlPrefix+code)
	pipe.Del(ctx, statsPrefix+code)
	pipe.LRem(ctx, urlListKey, 0, code)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *RedisStore) List(ctx context.Context) ([]*URLEntry, error) {
	codes, err := s.client.LRange(ctx, urlListKey, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	entries := make([]*URLEntry, 0, len(codes))
	for _, code := range codes {
		e, err := s.Get(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("get %s: %w", code, err)
		}
		if e != nil {
			entries = append(entries, e)
		}
	}
	return entries, nil
}
