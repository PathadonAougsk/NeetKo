package storage_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"neetneko/backend/internal/storage"
)

const maxSize = 2 << 20 // the 2 MB avatar limit

func newR2(t *testing.T, secret string) *storage.R2Storage {
	t.Helper()
	r2, err := storage.NewR2Storage(context.Background(), "bucket", "account", "key", secret)
	if err != nil {
		t.Fatal(err)
	}
	return r2
}

func TestAvatarKey(t *testing.T) {
	if got, want := storage.AvatarKey("abc"), "users/abc/profile/abc.png"; got != want {
		t.Errorf("AvatarKey = %q, want %q", got, want)
	}
}

func TestCoverKey(t *testing.T) {
	if got, want := storage.CoverKey("abc"), "novels/abc/cover/abc"; got != want {
		t.Errorf("CoverKey = %q, want %q", got, want)
	}
}

// URLs are signed locally, so these tests need no network or real credentials.
func TestPresignUpload(t *testing.T) {
	req, err := newR2(t, "topsecret").PresignUpload(context.Background(), storage.AvatarKey("abc"), "image/png", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodPut {
		t.Errorf("method = %q, want PUT", req.Method)
	}

	u, err := url.Parse(req.URL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "https" || u.Host != "bucket.account.r2.cloudflarestorage.com" {
		t.Errorf("address = %s://%s, want the bucket's R2 address over https", u.Scheme, u.Host)
	}
	if want := "/" + storage.AvatarKey("abc"); u.Path != want {
		t.Errorf("path = %q, want %q", u.Path, want)
	}

	q := u.Query()
	if q.Get("X-Amz-Signature") == "" || q.Get("X-Amz-Expires") == "" {
		t.Errorf("URL has no signature or expiry: %s", req.URL)
	}
	if got := q.Get("X-Amz-Credential"); !strings.HasPrefix(got, "key/") || !strings.Contains(got, "/auto/s3/") {
		t.Errorf("credential = %q, want key ID %q and region %q", got, "key", "auto")
	}
	if strings.Contains(req.URL, "topsecret") {
		t.Error("URL contains the secret key")
	}

	// R2 only enforces the headers that are part of the signature. Without
	// content-length, a client could upload a file of any size.
	signed := strings.Split(q.Get("X-Amz-SignedHeaders"), ";")
	for name, want := range map[string]string{
		"content-length": "1000",
		"content-type":   "image/png",
		"cache-control":  "public, max-age=600",
	} {
		found := false
		for _, s := range signed {
			found = found || s == name
		}
		if !found {
			t.Errorf("%s is not signed, signed headers = %v", name, signed)
		}
		if got := req.SignedHeader.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestPresignUploadSize(t *testing.T) {
	r2 := newR2(t, "secret")
	tests := []struct {
		name string
		size int64
		ok   bool
	}{
		{"negative", -1, false},
		{"empty", 0, false},
		{"smallest", 1, true},
		{"largest", maxSize, true},
		{"too big", maxSize + 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := r2.PresignUpload(context.Background(), storage.AvatarKey("abc"), "image/png", tt.size)
			if (err == nil) != tt.ok {
				t.Fatalf("size %d: err = %v, want ok = %v", tt.size, err, tt.ok)
			}
			if !tt.ok && !errors.Is(err, storage.ErrAvatarSize) {
				t.Errorf("size %d: err = %v, want ErrAvatarSize", tt.size, err)
			}
			if !tt.ok && req != nil {
				t.Errorf("size %d: got a URL along with the error", tt.size)
			}
		})
	}
}

func TestPresignUploadNoCredentials(t *testing.T) {
	// Signing without credentials must fail instead of returning an unusable URL.
	if _, err := newR2(t, "").PresignUpload(context.Background(), storage.AvatarKey("abc"), "image/png", 1000); err == nil {
		t.Error("presign with an empty secret succeeded, want an error")
	}
}
