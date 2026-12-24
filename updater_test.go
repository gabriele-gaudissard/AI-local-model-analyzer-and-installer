package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type updateMetadataTransport func(*http.Request) (*http.Response, error)

func (f updateMetadataTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestNewerReleaseWithoutCompatibleAssetIsNotAnUpdate(t *testing.T) {
	old := updateClient
	defer func() { updateClient = old }()
	calls := 0
	updateClient = &http.Client{Transport: updateMetadataTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"tag_name":"v99.0","assets":[{"name":"wrong-architecture","size":123}]}`)), Header: make(http.Header)}, nil
	})}
	u, e := checkUpdate(context.Background())
	if e != nil || u != nil || calls != 1 {
		t.Fatalf("incompatible release offered or downloaded: %v %v %d", u, e, calls)
	}
}
func TestUpdateVersions(t *testing.T) {
	for _, x := range []string{"v4.5", "v4.4.1", "v5.0"} {
		if !newer(x, "4.4.0") {
			t.Fatal(x)
		}
	}
	for _, x := range []string{"v4.4", "v4.3", "v4.4-beta", "v4.4/evil", ""} {
		if newer(x, "4.4.0") {
			t.Fatal(x)
		}
	}
}
func TestUpdateHash(t *testing.T) {
	h := digest([]byte("test"))
	if got, e := manifestHash([]byte(h+"  model\n"), "model"); e != nil || got != h {
		t.Fatal(got, e)
	}
	if _, e := manifestHash([]byte(h+" model\n"+h+" model"), "model"); e == nil {
		t.Fatal("duplicate")
	}
}
