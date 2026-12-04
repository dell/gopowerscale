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

package apiv27

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/dell/gopowerscale/api"
	apiv1 "github.com/dell/gopowerscale/api/v1"
)

// snapshotsPathV27 is the OneFS 9.16.0+ (PAPI v27) snapshot collection. With
// the zone query parameter, OneFS scopes every snapshot operation to that
// access zone when the zone's snapshot_zone_aware setting is enabled.
const snapshotsPathV27 = "platform/27/snapshot/snapshots"

var errEmptySnapshotIdentity = errors.New("snapshot identity cannot be empty")

// zoneQS builds the query string carrying the access zone for a v27 snapshot request.
func zoneQS(zone string) api.OrderedValues {
	if zone == "" {
		return nil
	}
	return api.OrderedValues{{[]byte("zone"), []byte(zone)}}
}

// GetIsiSnapshotsWithZone lists the snapshots visible in the given access
// zone, following resume tokens until every page has been read. The zone is sent
// only on the first request: OneFS rejects zone (and every other argument)
// together with resume, and the resume token already carries the original query.
// The request is issued without a PAPI version check, and PowerScale errors are
// returned unchanged.
func GetIsiSnapshotsWithZone(
	ctx context.Context,
	client api.Client,
	zone string,
) (*apiv1.GetIsiSnapshotsResp, error) {
	// PAPI call: GET https://1.2.3.4:8080/platform/27/snapshot/snapshots?zone=<zone>
	var resp *apiv1.GetIsiSnapshotsResp
	if err := client.Get(ctx, snapshotsPathV27, "", zoneQS(zone), nil, &resp); err != nil {
		return nil, err
	}
	if resp == nil {
		resp = &apiv1.GetIsiSnapshotsResp{}
	}
	snapshotList := resp.SnapshotList

	for resp.Resume != "" {
		snapshotQS := api.OrderedValues{{[]byte("resume"), []byte(resp.Resume)}}

		var newResp *apiv1.GetIsiSnapshotsResp
		// PAPI call: GET https://1.2.3.4:8080/platform/27/snapshot/snapshots?resume=<resume token>
		if err := client.Get(ctx, snapshotsPathV27, "", snapshotQS, nil, &newResp); err != nil {
			return nil, err
		}
		if newResp == nil {
			newResp = &apiv1.GetIsiSnapshotsResp{}
		}

		snapshotList = append(snapshotList, newResp.SnapshotList...)
		resp = newResp
	}

	return &apiv1.GetIsiSnapshotsResp{
		SnapshotList: snapshotList,
		Total:        resp.Total,
		Resume:       resp.Resume,
	}, nil
}

// GetIsiSnapshotWithZone queries an individual snapshot, by ID or name, in the
// given access zone. A snapshot that belongs to a different zone is reported
// by PowerScale as not found; that error is returned unchanged.
func GetIsiSnapshotWithZone(
	ctx context.Context,
	client api.Client,
	identity, zone string,
) (*apiv1.IsiSnapshot, error) {
	if identity == "" {
		return nil, errEmptySnapshotIdentity
	}

	// PAPI call: GET https://1.2.3.4:8080/platform/27/snapshot/snapshots/<id|name>?zone=<zone>
	var resp *apiv1.GetIsiSnapshotsResp
	if err := client.Get(ctx, snapshotsPathV27, url.PathEscape(identity), zoneQS(zone), nil, &resp); err != nil {
		return nil, err
	}
	// PAPI returns the snapshot in a single-entry list with the same structure
	// as the collection response.
	if resp == nil || len(resp.SnapshotList) == 0 {
		return nil, fmt.Errorf("no snapshot returned for %q in zone %q", identity, zone)
	}
	return resp.SnapshotList[0], nil
}

// CreateIsiSnapshotWithZone creates a snapshot of path, optionally named, in
// the given access zone. When the zone is snapshot-zone-aware, OneFS validates
// that path belongs to that zone. PowerScale errors are returned unchanged.
func CreateIsiSnapshotWithZone(
	ctx context.Context,
	client api.Client,
	path, name, zone string,
) (*apiv1.IsiSnapshot, error) {
	if path == "" {
		return nil, errors.New("no path set")
	}

	// PAPI call: POST https://1.2.3.4:8080/platform/27/snapshot/snapshots?zone=<zone>
	//            Content-Type: application/json
	//            {path: "/path/to/volume"
	//             name: "snapshot_name"  <--- optional
	//            }
	var resp *apiv1.IsiSnapshot
	if err := client.Post(ctx, snapshotsPathV27, "", zoneQS(zone), nil, &apiv1.SnapshotPath{Path: path, Name: name}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// RemoveIsiSnapshotWithZone deletes the snapshot matching identity (ID or name)
// in the given access zone. An empty identity is rejected because it would
// address the collection endpoint, which bulk-deletes snapshots.
func RemoveIsiSnapshotWithZone(
	ctx context.Context,
	client api.Client,
	identity, zone string,
) error {
	if identity == "" {
		return errEmptySnapshotIdentity
	}

	// PAPI call: DELETE https://1.2.3.4:8080/platform/27/snapshot/snapshots/<id|name>?zone=<zone>
	return client.Delete(ctx, snapshotsPathV27, url.PathEscape(identity), zoneQS(zone), nil, nil)
}
