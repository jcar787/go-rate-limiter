package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"
	
	"github.com/jcar787/rate-limiter/internal/limiter"
)

// response struct for decoding JSON
type allowedResp struct {
	Allowed bool   `json:"allowed"`
	Count   int    `json:"count"`
	Limit   int    `json:"limit"`
	Window  string `json:"window"`
	ResetIn int64  `json:"reset_in"`
	Algo    string `json:"algo"`
}

func TestAllowHandler_FixedWindow(t *testing.T) {
	//given
	l := limiter.NewFixedWindowLimiter(3, time.Second)
	router := NewRouter(l)
	
	// spin up test server
	ts := httptest.NewServer(router)
	defer ts.Close()
	
	client := ts.Client()
	
	//hit /api/allow 3 times -> should be allowed
	for i := 1; i < 4; i++ {
		res, err := client.Get(ts.URL + "/api/allow?user=alice")
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer res.Body.Close()
		
		var ar allowedResp
		if err := json.NewDecoder(res.Body).Decode(&ar); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		
		fmt.Printf("%#v\n\n", ar)
		
		if !ar.Allowed {
			t.Errorf("expected request %d to be allowed but got blocked", i)
		}
		if ar.Count != i {
			t.Errorf("expected count=%d, got %d", i, ar.Count)
		}
	}
	// 4th request - this should be blocked
	res, err := client.Get(ts.URL + "/api/allow?user=alice&algo=fixed")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	
	defer res.Body.Close()
	
	var ar allowedResp
	if err := json.NewDecoder(res.Body).Decode(&ar); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	fmt.Printf("%#v\n\n", ar)
	if ar.Allowed {
		t.Errorf("expected 4th request to be blocked, got allowed")
	}
}

func newTokenBucketRouter(capacity int, refillRate float64) *httptest.Server {
	l := limiter.NewTokenBucketLimiter(capacity, refillRate)
	return httptest.NewServer(NewRouter(l))
}

func TestAllowHandler_TokenBucket(t *testing.T) {
	ts := newTokenBucketRouter(3, 2)
	defer ts.Close()
	
	client := ts.Client()
	
	for i := 1; i <= 3; i++ {
		resp, err := client.Get(ts.URL + "/api/allow?user=carol")
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		defer resp.Body.Close()
		
		var ar allowedResp
		if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
			t.Fatalf("decode %d failed: %v", i, err)
		}
		
		fmt.Printf("%#v\n\n", ar)
		
		if !ar.Allowed {
			t.Errorf("expected request %d allowed, got blocked", i)
		}
	}
	
	// 4th request blocked
	resp, _ := client.Get(ts.URL + "/api/allow?user=carol")
	defer resp.Body.Close()
	
	var ar allowedResp
	_ = json.NewDecoder(resp.Body).Decode(&ar)
	
	fmt.Printf("%#v\n\n", ar)
	if ar.Allowed {
		t.Errorf("expected 4th request blocked immediately")
	}
	
	// wait 0.6s -> should refill 1 token
	time.Sleep(600 * time.Millisecond)
	resp, _ = client.Get(ts.URL + "/api/allow?user=carol")
	defer resp.Body.Close()
	_ = json.NewDecoder(resp.Body).Decode(&ar)
	
	fmt.Printf("%#v\n\n", ar)
	
	if !ar.Allowed {
		t.Errorf("expected request allowed after refill")
	}
}
