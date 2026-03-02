package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

////////////////////////////////////////////////////////////////
//////////////////////// DESIGN OVERVIEW ///////////////////////
////////////////////////////////////////////////////////////////

/*
URL SHORTENER - LOW LEVEL DESIGN

GOAL:
Convert long URL → short code
Resolve short code → original URL

-------------------------------------------------------------

CORE COMPONENTS:

1. URLStore
   - Stores mapping: shortCode → URLRecord

2. ID Generator
   - Auto increment ID
   - Convert ID → Base62

3. Base62 Encoder
   - Generates compact short strings

4. HTTP Handlers
   - Create short URL
   - Redirect

-------------------------------------------------------------

DESIGN DECISIONS:

1. Use Base62 encoding:
   Characters:
   [a-zA-Z0-9]
   62 possible chars

2. Use auto-increment ID:
   Unique and collision-free.

3. Store mapping in HashMap:
   O(1) lookup.

4. Add expiry support.

5. Thread-safe via mutex.

-------------------------------------------------------------
*/

////////////////////////////////////////////////////////////////
//////////////////////// BASE62 ENCODER ////////////////////////
////////////////////////////////////////////////////////////////

const base62Chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

/*
Encode integer ID into Base62 string.
*/
func encodeBase62(num int64) string {

	if num == 0 {
		return string(base62Chars[0])
	}

	var result strings.Builder

	for num > 0 {
		remainder := num % 62
		result.WriteByte(base62Chars[remainder])
		num /= 62
	}

	return result.String()
}

////////////////////////////////////////////////////////////////
//////////////////////// URL RECORD ////////////////////////////
////////////////////////////////////////////////////////////////

/*
URLRecord represents stored URL metadata.
*/
type URLRecord struct {
	OriginalURL string
	CreatedAt   time.Time
	Expiry      *time.Time
	Clicks      int
}

////////////////////////////////////////////////////////////////
//////////////////////// URL STORE /////////////////////////////
////////////////////////////////////////////////////////////////

type URLStore struct {
	mu        sync.RWMutex
	urls      map[string]*URLRecord
	idCounter int64
	domain    string
}

/*
NewURLStore initializes storage.
*/
func NewURLStore(domain string) *URLStore {
	return &URLStore{
		urls:   make(map[string]*URLRecord),
		domain: domain,
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// CREATE SHORT URL //////////////////////
////////////////////////////////////////////////////////////////

/*
ShortenURL creates short URL.

Supports:
- Optional custom alias
- Optional expiry
*/
func (s *URLStore) ShortenURL(originalURL string,
	customAlias string,
	expiry *time.Time) (string, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	var shortCode string

	// If custom alias provided
	if customAlias != "" {

		if _, exists := s.urls[customAlias]; exists {
			return "", errors.New("alias already exists")
		}

		shortCode = customAlias

	} else {
		// Auto generate ID
		s.idCounter++
		shortCode = encodeBase62(s.idCounter)
	}

	s.urls[shortCode] = &URLRecord{
		OriginalURL: originalURL,
		CreatedAt:   time.Now(),
		Expiry:      expiry,
		Clicks:      0,
	}

	return s.domain + "/" + shortCode, nil
}

////////////////////////////////////////////////////////////////
//////////////////////// RESOLVE URL ///////////////////////////
////////////////////////////////////////////////////////////////

/*
Resolve returns original URL for short code.

Checks:
- Exists?
- Expired?
*/
func (s *URLStore) Resolve(shortCode string) (string, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	record, exists := s.urls[shortCode]
	if !exists {
		return "", errors.New("not found")
	}

	// Check expiry
	if record.Expiry != nil && time.Now().After(*record.Expiry) {
		delete(s.urls, shortCode)
		return "", errors.New("expired")
	}

	record.Clicks++

	return record.OriginalURL, nil
}

////////////////////////////////////////////////////////////////
//////////////////////// HTTP HANDLERS /////////////////////////
////////////////////////////////////////////////////////////////

func main() {

	store := NewURLStore("http://short.ly")

	/*
		Create short URL endpoint:

		Example:
		http://localhost:8080/create?url=https://google.com
	*/
	http.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {

		longURL := r.URL.Query().Get("url")
		custom := r.URL.Query().Get("alias")
		expiryParam := r.URL.Query().Get("expiry")

		var expiry *time.Time

		if expiryParam != "" {
			minutes, _ := strconv.Atoi(expiryParam)
			t := time.Now().Add(time.Duration(minutes) * time.Minute)
			expiry = &t
		}

		shortURL, err := store.ShortenURL(longURL, custom, expiry)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		fmt.Fprintln(w, shortURL)
	})

	/*
		Redirect endpoint:

		http://localhost:8080/{shortCode}
	*/
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		shortCode := strings.TrimPrefix(r.URL.Path, "/")

		if shortCode == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		originalURL, err := store.Resolve(shortCode)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Redirect(w, r, originalURL, http.StatusFound)
	})

	fmt.Println("Server running at :8080")
	http.ListenAndServe(":8080", nil)
}
