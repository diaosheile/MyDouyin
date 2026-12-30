package yt

import (
	"context"
	"crypto/sha1"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWebCookieAuthHeader(t *testing.T) {
	const nowSec int64 = 1700000000
	const origin = "https://www.youtube.com"
	wantHash := func(val string) string {
		sum := sha1.Sum([]byte(fmt.Sprintf("%d %s %s", nowSec, val, origin)))
		return fmt.Sprintf("%d_%x", nowSec, sum)
	}

	got := webAuthorizationFor("SAPISID=s1; __Secure-1PAPISID=p1; __Secure-3PAPISID=p3; OTHER=x", origin, time.Unix(nowSec, 0))
	want := "SAPISIDHASH " + wantHash("s1") + " SAPISID1PHASH " + wantHash("p1") + " SAPISID3PHASH " + wantHash("p3")
	if got != want {
		t.Fatalf("webAuthorizationFor = %q, want %q", got, want)
	}

	// Fallback when SAPISID is absent but __Secure-3PAPISID is present.
	gotFallback := webAuthorizationFor("__Secure-3PAPISID=only3p", origin, time.Unix(nowSec, 0))
	wantFallback := "SAPISIDHASH " + wantHash("only3p") + " SAPISID3PHASH " + wantHash("only3p")
	if gotFallback != wantFallback {
		t.Fatalf("fallback webAuthorizationFor = %q, want %q", gotFallback, wantFallback)
	}

	if empty := webAuthorizationFor("PREF=tz=Asia.Shanghai", origin, time.Unix(nowSec, 0)); empty != "" {
		t.Fatalf("expected empty header without SAPISID cookies, got %q", empty)
	}
}

func TestCommentsUsesWebCookiesAndSAPISIDHASH(t *testing.T) {
	const signedIn = "SAPISID=abc123; __Secure-3PAPISID=xyz789; LOGIN_INFO=ok"
	const fixedUnix int64 = 1730000000

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/youtubei/v1/next" {
			http.NotFound(w, r)
			return
		}
		hits.Add(1)
		if r.Header.Get("Cookie") != signedIn {
			t.Errorf("Cookie = %q, want %q", r.Header.Get("Cookie"), signedIn)
		}
		if r.Header.Get("X-Origin") != defaultBaseURL {
			t.Errorf("X-Origin = %q, want %q", r.Header.Get("X-Origin"), defaultBaseURL)
		}
		if r.Header.Get("X-Goog-AuthUser") != "0" {
			t.Errorf("X-Goog-AuthUser = %q, want 0", r.Header.Get("X-Goog-AuthUser"))
		}
		wantAuth := webAuthorizationFor(signedIn, defaultBaseURL, time.Unix(fixedUnix, 0))
		if r.Header.Get("Authorization") != wantAuth {
			t.Errorf("Authorization = %q, want %q", r.Header.Get("Authorization"), wantAuth)
		}
		_, _ = w.Write([]byte(`{"onResponseReceivedEndpoints":[{"appendContinuationItemsAction":{"continuationItems":[{"commentRenderer":{"commentId":"rep1","authorText":{"simpleText":"ReplyAuthor"},"contentText":{"runs":[{"text":"Reply body ok"}]}}}]}}]}`))
	}))
	defer srv.Close()

	c := New(Config{
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL,
		WebCookies: func() string { return signedIn },
	})
	c.nowFn = func() time.Time { return time.Unix(fixedUnix, 0) }

	page, err := c.Comments(context.Background(), "reply-cont-tok")
	if err != nil {
		t.Fatalf("Comments with web cookies failed: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected 1 authenticated request, got %d", hits.Load())
	}
	if len(page.Items) != 1 || page.Items[0].ID != "rep1" || page.Items[0].Text != "Reply body ok" {
		t.Fatalf("unexpected reply page: %+v", page)
	}
}

func TestPostInnerTubeRetriesOn403WithWebCookiesAndSAPISIDHASH(t *testing.T) {
	const signedIn = "SAPISID=abc123; __Secure-3PAPISID=xyz789; LOGIN_INFO=ok"
	const fixedUnix int64 = 1730000000

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			if r.Header.Get("Cookie") == signedIn {
				t.Errorf("first attempt unexpectedly sent signed-in Cookie: %q", r.Header.Get("Cookie"))
			}
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<html><title>Sorry...</title></html>`))
			return
		}
		if r.Header.Get("Cookie") != signedIn {
			t.Errorf("retry Cookie = %q, want %q", r.Header.Get("Cookie"), signedIn)
		}
		if r.Header.Get("X-Origin") != defaultBaseURL {
			t.Errorf("retry X-Origin = %q, want %q", r.Header.Get("X-Origin"), defaultBaseURL)
		}
		if r.Header.Get("X-Goog-AuthUser") != "0" {
			t.Errorf("retry X-Goog-AuthUser = %q, want 0", r.Header.Get("X-Goog-AuthUser"))
		}
		wantAuth := webAuthorizationFor(signedIn, defaultBaseURL, time.Unix(fixedUnix, 0))
		if r.Header.Get("Authorization") != wantAuth {
			t.Errorf("retry Authorization = %q, want %q", r.Header.Get("Authorization"), wantAuth)
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New(Config{
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL,
		WebCookies: func() string { return signedIn },
	})
	c.nowFn = func() time.Time { return time.Unix(fixedUnix, 0) }

	doc, err := c.postInnerTube(context.Background(), "next", map[string]any{"continuation": "tok"})
	if err != nil {
		t.Fatalf("postInnerTube with 403 web-cookie retry failed: %v", err)
	}
	if hits.Load() != 2 || doc["ok"] != true {
		t.Fatalf("expected 2 requests and ok=true, got hits=%d doc=%v", hits.Load(), doc)
	}
}

func TestComments403WithoutWebCookiesDoesNotRetry(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	c := New(Config{
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL,
		WebCookies: func() string { return "" },
	})
	_, err := c.Comments(context.Background(), "reply-cont-tok")
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("expected HTTP 403 error, got %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected 1 request without WebCookies, got %d", hits.Load())
	}
}

func TestPostInnerTube200DoesNotReadWebCookies(t *testing.T) {
	var cookieReads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New(Config{
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL,
		WebCookies: func() string {
			cookieReads.Add(1)
			return "SAPISID=unused"
		},
	})
	if _, err := c.postInnerTube(context.Background(), "next", map[string]any{"continuation": "ok-tok"}); err != nil {
		t.Fatalf("postInnerTube failed: %v", err)
	}
	if cookieReads.Load() != 0 {
		t.Fatalf("WebCookies should not be read when anonymous request returns 200, reads=%d", cookieReads.Load())
	}
}
