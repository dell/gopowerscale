/*
Copyright (c) 2026 Dell Inc. or its subsidiaries. All Rights Reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package gopowerscale

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dell/gopowerscale/api"
	"github.com/stretchr/testify/assert"
)

// wireRequest records a snapshot request as it went out on the wire.
type wireRequest struct {
	method  string
	path    string
	zone    string
	hasZone bool
	body    string
}

// fakeSnapshotOneFS is a fake OneFS that reports a PAPI version from
// /platform/latest and records every other request.
type fakeSnapshotOneFS struct {
	requests      []wireRequest
	latestQueries int
}

// newZoneSnapshotTestClient starts a fake OneFS. When rejectV27 is true, every
// v27 snapshot request is answered with the 404 OneFS returns for a snapshot
// outside the caller's zone (or an unsupported endpoint).
func newZoneSnapshotTestClient(t *testing.T, onefsVersion string, rejectV27 bool) (*Client, *fakeSnapshotOneFS, func()) {
	t.Helper()

	fake := &fakeSnapshotOneFS{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/platform/latest") {
			fake.latestQueries++
			_ = json.NewEncoder(w).Encode(map[string]string{"latest": onefsVersion})
			return
		}

		raw, _ := io.ReadAll(r.Body)
		zone, hasZone := r.URL.Query()["zone"]
		req := wireRequest{method: r.Method, path: r.URL.EscapedPath(), hasZone: hasZone, body: string(raw)}
		if hasZone {
			req.zone = zone[0]
		}
		fake.requests = append(fake.requests, req)

		w.Header().Set("Content-Type", "application/json")
		if rejectV27 && strings.HasPrefix(r.URL.Path, "/platform/27/") {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"errors": []map[string]string{{"code": "AEC_NOT_FOUND", "message": "Path not found"}},
			})
			return
		}

		snapshot := map[string]interface{}{"id": 12345, "name": "snap1", "path": "/ifs/tenant-a/vol-1"}
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"snapshots": []interface{}{snapshot}, "total": 1})
		case http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(snapshot)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))

	apiClient, err := api.New(context.Background(), server.URL, "user", "pass", "", 0, 0, nil)
	assert.NoError(t, err)

	return &Client{apiClient}, fake, server.Close
}

// callAllZoneSnapshotAPIs invokes every zone-aware snapshot API once and
// returns the errors in call order: list, get, create, delete.
func callAllZoneSnapshotAPIs(client *Client, zone string) []error {
	_, listErr := client.GetIsiSnapshotsWithZone(defaultCtx, zone)
	_, getErr := client.GetIsiSnapshotWithZone(defaultCtx, "snap 1", zone)
	_, createErr := client.CreateIsiSnapshotWithZone(defaultCtx, "/ifs/tenant-a/vol-1", "snap1", zone)
	removeErr := client.RemoveIsiSnapshotWithZone(defaultCtx, "12345", zone)
	return []error{listErr, getErr, createErr, removeErr}
}

// System and non-System zones are both sent to the v27 endpoints, with the
// zone value passed through unchanged.
func TestZoneSnapshotWire_V27EndpointsCarryZone(t *testing.T) {
	for _, zone := range []string{"tenant-a", "System"} {
		t.Run(zone, func(t *testing.T) {
			client, fake, closeFn := newZoneSnapshotTestClient(t, "9.16", false)
			defer closeFn()

			for _, err := range callAllZoneSnapshotAPIs(client, zone) {
				assert.NoError(t, err)
			}

			want := []wireRequest{
				{method: http.MethodGet, path: "/platform/27/snapshot/snapshots/", zone: zone, hasZone: true},
				{method: http.MethodGet, path: "/platform/27/snapshot/snapshots/snap%201", zone: zone, hasZone: true},
				{method: http.MethodPost, path: "/platform/27/snapshot/snapshots/", zone: zone, hasZone: true},
				{method: http.MethodDelete, path: "/platform/27/snapshot/snapshots/12345", zone: zone, hasZone: true},
			}
			if assert.Len(t, fake.requests, len(want)) {
				for i, w := range want {
					got := fake.requests[i]
					got.body = ""
					assert.Equal(t, w, got)
				}
				assert.JSONEq(t, `{"path":"/ifs/tenant-a/vol-1","name":"snap1"}`, fake.requests[2].body)
			}
		})
	}
}

// The v27 APIs never check the PAPI version first: even against a cluster that
// reports a pre-v27 version, the v27 request is sent, the PowerScale error is
// returned to the caller, and nothing is retried through a v1 endpoint.
func TestZoneSnapshotWire_NoPrevalidationOrV1Fallback(t *testing.T) {
	client, fake, closeFn := newZoneSnapshotTestClient(t, "8.2", true)
	defer closeFn()
	latestAtStartup := fake.latestQueries

	for _, err := range callAllZoneSnapshotAPIs(client, "tenant-a") {
		var jsonErr *api.JSONError
		if assert.True(t, errors.As(err, &jsonErr), "expected *api.JSONError, got %v", err) {
			assert.Equal(t, http.StatusNotFound, jsonErr.StatusCode)
		}
	}

	assert.Equal(t, latestAtStartup, fake.latestQueries, "no PAPI version query may be made by the v27 snapshot APIs")
	if assert.Len(t, fake.requests, 4) {
		for _, req := range fake.requests {
			assert.True(t, strings.HasPrefix(req.path, "/platform/27/snapshot/snapshots/"), req.path)
			assert.Equal(t, "tenant-a", req.zone)
		}
	}
}

// Existing v1 callers are unaffected: they keep using the v1 endpoint without
// a zone query parameter.
func TestZoneSnapshotWire_V1CallersUnchanged(t *testing.T) {
	client, fake, closeFn := newZoneSnapshotTestClient(t, "9.16", true)
	defer closeFn()

	snapshots, err := client.GetSnapshots(defaultCtx)
	assert.NoError(t, err)
	assert.Len(t, snapshots, 1)

	_, err = client.CreateSnapshotWithPath(defaultCtx, "/ifs/data/vol-1", "snap1")
	assert.NoError(t, err)

	if assert.Len(t, fake.requests, 2) {
		for _, req := range fake.requests {
			assert.Equal(t, "/platform/1/snapshot/snapshots/", req.path)
			assert.False(t, req.hasZone, "v1 snapshot requests must not carry a zone query parameter")
		}
	}
}
