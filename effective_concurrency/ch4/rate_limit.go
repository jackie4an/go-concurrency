package ch4

import (
	"net/http"
	"sync"
	"time"
)

type RateLimit interface {
	Wait()
}

type ChannelRate struct {
	bucket chan struct{}
	ticker *time.Ticker
	done   chan struct{}
}

func NewChannelRate(rate float64, limit int) *ChannelRate {
	ret := &ChannelRate{
		bucket: make(chan struct{}),
		ticker: time.NewTicker(time.Duration(1/rate) * time.Second),
		done:   make(chan struct{}),
	}
	for range limit {
		ret.bucket <- struct{}{}
	}
	go func() {
		for {
			select {
			case <-ret.done:
				return
			case <-ret.ticker.C:
				select {
				case ret.bucket <- struct{}{}:
				default:
				}
			}
		}
	}()
	return ret
}

func (s *ChannelRate) Wait() {
	<-s.bucket
}

func (s *ChannelRate) Close() {
	close(s.done)
	s.ticker.Stop()
}

type Limiter struct {
	mu         sync.Mutex
	rate       int
	bucketSize int
	nTokens    int
	lastToken  time.Time
}

func NewLimiter(rate, limit int) *Limiter {
	return &Limiter{
		rate:       rate,
		bucketSize: limit,
		nTokens:    limit,
		lastToken:  time.Now(),
	}
}

func (s *Limiter) Wait() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nTokens > 0 {
		s.nTokens--
		return
	}
	elapsed := time.Since(s.lastToken)
	period := time.Second / time.Duration(s.rate)
	nTokens := elapsed.Nanoseconds() / period.Nanoseconds()
	s.nTokens = min(int(nTokens), s.bucketSize)
	s.lastToken = s.lastToken.Add(time.Duration(nTokens) * period)
	if s.nTokens > 0 {
		s.nTokens--
		return
	}
	next := s.lastToken.Add(period)
	wait := time.Until(next)
	if wait >= 0 {
		time.Sleep(wait)
	}
	s.lastToken = next
}

func handler(w http.ResponseWriter, r *http.Request) {
	// limiter.Wait()
	// handle request
}
