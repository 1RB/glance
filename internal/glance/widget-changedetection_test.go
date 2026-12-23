package glance

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestChangeDetectionInstanceURLTrailingSlash(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/changes/api/v1/watch":
			w.Write([]byte(`{"abc": {}}`))
		case "/changes/api/v1/watch/abc":
			w.Write([]byte(`{"url": "https://example.com", "last_changed": 100}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	for _, suffix := range []string{"", "/", "//"} {
		var widget changeDetectionWidget
		if err := yaml.Unmarshal([]byte("instance-url: "+server.URL+"/changes"+suffix), &widget); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := widget.initialize(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		widget.update(context.Background())

		if widget.Error != nil {
			t.Fatalf("suffix %q: unexpected error: %v", suffix, widget.Error)
		}

		if len(widget.ChangeDetections) != 1 {
			t.Fatalf("suffix %q: got %d watches, want 1", suffix, len(widget.ChangeDetections))
		}

		want := server.URL + "/changes/diff/abc?from_version=99"
		if got := widget.ChangeDetections[0].DiffURL; got != want {
			t.Errorf("suffix %q: diff URL = %q, want %q", suffix, got, want)
		}
	}
}

func TestChangeDetectionRefreshesWatchList(t *testing.T) {
	watches := map[string]string{"old": "Pricing Page"}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/watch" {
			list := make(map[string]struct{})
			for uuid := range watches {
				list[uuid] = struct{}{}
			}
			json.NewEncoder(w).Encode(list)
			return
		}

		title, ok := watches[strings.TrimPrefix(r.URL.Path, "/api/v1/watch/")]
		if !ok {
			http.NotFound(w, r)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"title": title})
	}))
	defer server.Close()

	widget := changeDetectionWidget{InstanceURL: server.URL}
	if err := widget.initialize(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, want := range []string{"Pricing Page", "Release Notes"} {
		widget.update(context.Background())

		if widget.Error != nil {
			t.Fatalf("%s: unexpected error: %v", want, widget.Error)
		}

		if len(widget.ChangeDetections) != 1 || widget.ChangeDetections[0].Title != want {
			t.Fatalf("got watches %+v, want only %q", widget.ChangeDetections, want)
		}

		watches = map[string]string{"new": "Release Notes"}
	}
}
