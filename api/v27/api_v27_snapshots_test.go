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
	"testing"

	"github.com/dell/gopowerscale/api"
	apiv1 "github.com/dell/gopowerscale/api/v1"
	"github.com/dell/gopowerscale/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// snapshotRequest records the routing-relevant arguments of one api.Client call.
type snapshotRequest struct {
	path   string
	id     string
	params api.OrderedValues
	body   interface{}
}

// notFoundErr is the error OneFS returns for a snapshot outside the caller's zone.
var notFoundErr = &api.JSONError{
	StatusCode: 404,
	Err:        []api.Error{{Code: "AEC_NOT_FOUND", Message: "Snapshot not found"}},
}

func TestGetIsiSnapshotsWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("sends zone on the v27 collection endpoint", func(t *testing.T) {
		for _, zone := range []string{"tenant-a", "System"} {
			client := &mocks.Client{}
			var got []snapshotRequest
			client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
				*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{
					SnapshotList: []*apiv1.IsiSnapshot{{ID: 12345, Name: "snap1", Path: "/ifs/tenant-a/vol-1"}},
					Total:        1,
				}
			}).Once()

			resp, err := GetIsiSnapshotsWithZone(ctx, client, zone)

			assert.NoError(t, err)
			if assert.Len(t, got, 1) {
				assert.Equal(t, "platform/27/snapshot/snapshots", got[0].path)
				assert.Empty(t, got[0].id)
				assert.Equal(t, zone, got[0].params.StringGet("zone"))
				_, hasResume := got[0].params.StringGetOk("resume")
				assert.False(t, hasResume)
			}
			if assert.NotNil(t, resp) {
				assert.Len(t, resp.SnapshotList, 1)
				assert.Equal(t, int64(12345), resp.SnapshotList[0].ID)
			}
			client.AssertExpectations(t)
		}
	})

	t.Run("sends only the resume token on continuation pages", func(t *testing.T) {
		client := &mocks.Client{}
		var got []snapshotRequest
		pages := []*apiv1.GetIsiSnapshotsResp{
			{SnapshotList: []*apiv1.IsiSnapshot{{ID: 1}, {ID: 2}}, Total: 3, Resume: "tok1"},
			{SnapshotList: []*apiv1.IsiSnapshot{{ID: 3}}, Total: 3, Resume: ""},
		}
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, snapshotRequest{path: args.String(1), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = pages[len(got)-1]
		}).Twice()

		resp, err := GetIsiSnapshotsWithZone(ctx, client, "tenant-a")

		assert.NoError(t, err)
		if assert.Len(t, got, 2) {
			assert.Equal(t, "platform/27/snapshot/snapshots", got[1].path)
			assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
			assert.Equal(t, api.OrderedValues{{[]byte("resume"), []byte("tok1")}}, got[1].params)
		}
		if assert.NotNil(t, resp) {
			assert.Len(t, resp.SnapshotList, 3)
			assert.Equal(t, int64(3), resp.Total)
			assert.Empty(t, resp.Resume)
		}
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(notFoundErr).Once()

		resp, err := GetIsiSnapshotsWithZone(ctx, client, "tenant-a")

		assert.Nil(t, resp)
		assert.Same(t, notFoundErr, err)
		client.AssertNumberOfCalls(t, "Get", 1)
	})

	t.Run("returns a resume-page error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{Resume: "tok1"}
		}).Once()
		client.On("Get", anyArgs[0:6]...).Return(notFoundErr).Once()

		resp, err := GetIsiSnapshotsWithZone(ctx, client, "tenant-a")

		assert.Nil(t, resp)
		assert.Same(t, notFoundErr, err)
	})

	t.Run("treats empty page bodies as empty pages", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{SnapshotList: []*apiv1.IsiSnapshot{{ID: 1}}, Resume: "tok1"}
		}).Once()
		client.On("Get", anyArgs[0:6]...).Return(nil).Once()

		resp, err := GetIsiSnapshotsWithZone(ctx, client, "tenant-a")

		assert.NoError(t, err)
		if assert.NotNil(t, resp) {
			assert.Len(t, resp.SnapshotList, 1)
		}

		client = &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(nil).Once()

		resp, err = GetIsiSnapshotsWithZone(ctx, client, "tenant-a")

		assert.NoError(t, err)
		if assert.NotNil(t, resp) {
			assert.Empty(t, resp.SnapshotList)
		}
	})

	t.Run("empty zone sends request without zone parameter", func(t *testing.T) {
		client := &mocks.Client{}
		var got []snapshotRequest
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{
				SnapshotList: []*apiv1.IsiSnapshot{{ID: 101, Name: "snap1"}},
			}
		}).Once()

		resp, err := GetIsiSnapshotsWithZone(ctx, client, "")

		assert.NoError(t, err)
		if assert.NotNil(t, resp) {
			assert.Len(t, resp.SnapshotList, 1)
		}
		if assert.Len(t, got, 1) {
			assert.Nil(t, got[0].params)
		}
	})
}

func TestGetIsiSnapshotWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("sends zone on the v27 item endpoint", func(t *testing.T) {
		for identity, wantID := range map[string]string{"12345": "12345", "snap1": "snap1", "a/b c": "a%2Fb%20c"} {
			client := &mocks.Client{}
			var got []snapshotRequest
			client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
				*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{
					SnapshotList: []*apiv1.IsiSnapshot{{ID: 12345, Name: "snap1"}},
				}
			}).Once()

			snapshot, err := GetIsiSnapshotWithZone(ctx, client, identity, "tenant-a")

			assert.NoError(t, err)
			if assert.Len(t, got, 1) {
				assert.Equal(t, "platform/27/snapshot/snapshots", got[0].path)
				assert.Equal(t, wantID, got[0].id)
				assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
			}
			if assert.NotNil(t, snapshot) {
				assert.Equal(t, int64(12345), snapshot.ID)
			}
		}
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(notFoundErr).Once()

		snapshot, err := GetIsiSnapshotWithZone(ctx, client, "12345", "tenant-b")

		assert.Nil(t, snapshot)
		assert.Same(t, notFoundErr, err)
		client.AssertNumberOfCalls(t, "Get", 1)
	})

	t.Run("returns an error instead of panicking on an empty response", func(t *testing.T) {
		for _, resp := range []*apiv1.GetIsiSnapshotsResp{nil, {}} {
			client := &mocks.Client{}
			client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = resp
			}).Once()

			snapshot, err := GetIsiSnapshotWithZone(ctx, client, "12345", "tenant-a")

			assert.Nil(t, snapshot)
			assert.EqualError(t, err, `no snapshot returned for "12345" in zone "tenant-a"`)
		}
	})

	t.Run("rejects empty identity without a request", func(t *testing.T) {
		client := &mocks.Client{}

		snapshot, err := GetIsiSnapshotWithZone(ctx, client, "", "tenant-a")

		assert.Nil(t, snapshot)
		assert.EqualError(t, err, "snapshot identity cannot be empty")
		client.AssertNotCalled(t, "Get", anyArgs[0:6]...)
	})

	t.Run("empty zone sends request without zone parameter", func(t *testing.T) {
		client := &mocks.Client{}
		var got []snapshotRequest
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{
				SnapshotList: []*apiv1.IsiSnapshot{{ID: 12345, Name: "snap1"}},
			}
		}).Once()

		snapshot, err := GetIsiSnapshotWithZone(ctx, client, "12345", "")

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/snapshot/snapshots", got[0].path)
			assert.Equal(t, "12345", got[0].id)
			assert.Nil(t, got[0].params)
		}
		if assert.NotNil(t, snapshot) {
			assert.Equal(t, int64(12345), snapshot.ID)
		}
	})
}

func TestCreateIsiSnapshotWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("posts path and name to the v27 collection with zone", func(t *testing.T) {
		for _, tc := range []struct{ name, zone string }{{"snap1", "tenant-a"}, {"", "System"}} {
			client := &mocks.Client{}
			var got []snapshotRequest
			client.On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
				got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues), body: args.Get(5)})
				*args.Get(6).(**apiv1.IsiSnapshot) = &apiv1.IsiSnapshot{ID: 12345, Name: "snap1", Path: "/ifs/tenant-a/vol-1"}
			}).Once()

			snapshot, err := CreateIsiSnapshotWithZone(ctx, client, "/ifs/tenant-a/vol-1", tc.name, tc.zone)

			assert.NoError(t, err)
			if assert.Len(t, got, 1) {
				assert.Equal(t, "platform/27/snapshot/snapshots", got[0].path)
				assert.Empty(t, got[0].id)
				assert.Equal(t, tc.zone, got[0].params.StringGet("zone"))
				assert.Equal(t, &apiv1.SnapshotPath{Path: "/ifs/tenant-a/vol-1", Name: tc.name}, got[0].body)
			}
			if assert.NotNil(t, snapshot) {
				assert.Equal(t, int64(12345), snapshot.ID)
			}
		}
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Post", anyArgs...).Return(notFoundErr).Once()

		snapshot, err := CreateIsiSnapshotWithZone(ctx, client, "/ifs/tenant-b/vol-2", "snap2", "tenant-a")

		assert.Nil(t, snapshot)
		assert.Same(t, notFoundErr, err)
		client.AssertNumberOfCalls(t, "Post", 1)
	})

	t.Run("rejects empty path without a request", func(t *testing.T) {
		client := &mocks.Client{}

		snapshot, err := CreateIsiSnapshotWithZone(ctx, client, "", "snap1", "tenant-a")

		assert.Nil(t, snapshot)
		assert.EqualError(t, err, "no path set")
		client.AssertNotCalled(t, "Post", anyArgs...)
	})

	t.Run("empty zone creates snapshot without zone parameter", func(t *testing.T) {
		client := &mocks.Client{}
		var got []snapshotRequest
		client.On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues), body: args.Get(5)})
			*args.Get(6).(**apiv1.IsiSnapshot) = &apiv1.IsiSnapshot{ID: 12345, Name: "snap1", Path: "/ifs/data/vol-1"}
		}).Once()

		snapshot, err := CreateIsiSnapshotWithZone(ctx, client, "/ifs/data/vol-1", "snap1", "")

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/snapshot/snapshots", got[0].path)
			assert.Empty(t, got[0].id)
			assert.Nil(t, got[0].params)
			assert.Equal(t, &apiv1.SnapshotPath{Path: "/ifs/data/vol-1", Name: "snap1"}, got[0].body)
		}
		if assert.NotNil(t, snapshot) {
			assert.Equal(t, int64(12345), snapshot.ID)
		}
	})
}

func TestRemoveIsiSnapshotWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("deletes the v27 item with zone", func(t *testing.T) {
		for identity, wantID := range map[string]string{"12345": "12345", "snap1": "snap1", "a/b c": "a%2Fb%20c"} {
			client := &mocks.Client{}
			var got []snapshotRequest
			client.On("Delete", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
			}).Once()

			err := RemoveIsiSnapshotWithZone(ctx, client, identity, "tenant-a")

			assert.NoError(t, err)
			if assert.Len(t, got, 1) {
				assert.Equal(t, "platform/27/snapshot/snapshots", got[0].path)
				assert.Equal(t, wantID, got[0].id)
				assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
			}
		}
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Delete", anyArgs[0:6]...).Return(notFoundErr).Once()

		err := RemoveIsiSnapshotWithZone(ctx, client, "12345", "tenant-b")

		assert.Same(t, notFoundErr, err)
		client.AssertNumberOfCalls(t, "Delete", 1)
	})

	t.Run("rejects empty identity without a request", func(t *testing.T) {
		// An empty identity would address the collection endpoint, which
		// bulk-deletes snapshots, so it must never reach PowerScale.
		client := &mocks.Client{}

		err := RemoveIsiSnapshotWithZone(ctx, client, "", "tenant-a")

		assert.EqualError(t, err, "snapshot identity cannot be empty")
		client.AssertNotCalled(t, "Delete", anyArgs[0:6]...)
	})

	t.Run("empty zone deletes snapshot without zone parameter", func(t *testing.T) {
		client := &mocks.Client{}
		var got []snapshotRequest
		client.On("Delete", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, snapshotRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
		}).Once()

		err := RemoveIsiSnapshotWithZone(ctx, client, "12345", "")

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/snapshot/snapshots", got[0].path)
			assert.Equal(t, "12345", got[0].id)
			assert.Nil(t, got[0].params)
		}
	})
}
