/*
Copyright (c) 2019-2026 Dell Inc. or its subsidiaries. All Rights Reserved.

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
	"errors"
	"fmt"
	"testing"

	"github.com/dell/gopowerscale/api"
	apiv1 "github.com/dell/gopowerscale/api/v1"
	"github.com/dell/gopowerscale/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetSnapshots(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{}
	}).Once()
	_, err = client.GetSnapshots(context.Background())
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Get", anyArgs...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetSnapshots(context.Background())
	assert.NotNil(t, err)
}

func TestCreateSnapshot(t *testing.T) {
	volName := "testVol"
	snapshotName := "testSnapshot"
	volumePath := "/path/to/volume"

	// Successful snapshot creation
	client.API.(*mocks.Client).On("VolumePath", volName).Return(volumePath).Once()
	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Once()
	// Call the function
	_, err := client.CreateSnapshot(context.Background(), volName, snapshotName)
	assert.Nil(t, err)
}

func TestGetSnapshotsByPath(t *testing.T) {
	path := "testPath"
	volumePath := "/path/to/volume"

	// Mock snapshots
	mockSnapshots := SnapshotList{
		&apiv1.IsiSnapshot{Path: volumePath},
		&apiv1.IsiSnapshot{Path: "/another/path"},
	}

	// Successful retrieval of snapshots
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: mockSnapshots,
		}
	}).Once()
	client.API.(*mocks.Client).On("VolumePath", path).Return(volumePath).Twice()

	// Call the function
	result, err := client.GetSnapshotsByPath(context.Background(), path)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(result))
	assert.Equal(t, volumePath, result[0].Path)

	// Retrieval failure
	client.API.(*mocks.Client).On("Get", anyArgs...).Return(fmt.Errorf("retrieval failed")).Once()

	// Call the function
	result, err = client.GetSnapshotsByPath(context.Background(), path)
	assert.NotNil(t, err)
	assert.Equal(t, 0, len(result))
}

func TestGetIsiSnapshotByIdentity(t *testing.T) {
	// Test case 1: Successful retrieval of snapshot by identity
	client.API.(*mocks.Client).ExpectedCalls = nil

	snapshot := &apiv1.IsiSnapshot{
		ID:    1,
		Name:  "test_snapshot",
		Path:  "/path/to/snapshot",
		State: "available",
	}

	// Mock the Get method to simulate a successful response
	client.API.(*mocks.Client).On("Get", mock.Anything, "platform/1/snapshot/snapshots/test_identity", "", mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{snapshot},
		}
	}).Once()

	// Call the GetIsiSnapshotByIdentity function
	result, err := client.GetIsiSnapshotByIdentity(context.Background(), "test_identity")

	// Assertions
	assert.Nil(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, snapshot.ID, result.ID)
	assert.Equal(t, snapshot.Name, result.Name)
	assert.Equal(t, snapshot.Path, result.Path)
	assert.Equal(t, snapshot.State, result.State)

	// Test case 2: Error when snapshot is not found
	client.API.(*mocks.Client).On("Get", mock.Anything, "platform/1/snapshot/snapshots/test_identity", "", mock.Anything, mock.Anything, mock.Anything).
		Return(fmt.Errorf("snapshot not found")).Once()

	// Call the GetIsiSnapshotByIdentity function
	result, err = client.GetIsiSnapshotByIdentity(context.Background(), "test_identity")

	// Assertions
	assert.NotNil(t, err)
	assert.Nil(t, result)

	// Test case 3: Error handling in Get method (e.g., network error)
	client.API.(*mocks.Client).On("Get", mock.Anything, "platform/1/snapshot/snapshots/test_identity", "", mock.Anything, mock.Anything, mock.Anything).
		Return(fmt.Errorf("network error")).Once()

	// Call the GetIsiSnapshotByIdentity function
	result, err = client.GetIsiSnapshotByIdentity(context.Background(), "test_identity")

	// Assertions
	assert.NotNil(t, err)
	assert.Nil(t, result)

	// Assert expectations on mocks
	client.API.(*mocks.Client).AssertExpectations(t)
}

func TestIsSnapshotExistent(t *testing.T) {
	// Test case 1: Snapshot exists
	client.API.(*mocks.Client).ExpectedCalls = nil

	snapshot := &apiv1.IsiSnapshot{
		ID:    1,
		Name:  "test_snapshot",
		Path:  "/path/to/snapshot",
		State: "available",
	}

	// Mock the GetIsiSnapshotByIdentity to simulate a successful response
	client.API.(*mocks.Client).On("Get", mock.Anything, "platform/1/snapshot/snapshots/test_identity", "", mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{snapshot},
		}
	}).Once()

	// Call the IsSnapshotExistent function
	result := client.IsSnapshotExistent(context.Background(), "test_identity")

	// Assertions
	assert.True(t, result) // Snapshot exists

	// Test case 2: Snapshot does not exist
	client.API.(*mocks.Client).On("Get", mock.Anything, "platform/1/snapshot/snapshots/test_identity", "", mock.Anything, mock.Anything, mock.Anything).
		Return(fmt.Errorf("snapshot not found")).Once()

	// Call the IsSnapshotExistent function
	result = client.IsSnapshotExistent(context.Background(), "test_identity")

	// Assertions
	assert.False(t, result) // Snapshot does not exist

	// Test case 3: Error when fetching snapshot (e.g., network error)
	client.API.(*mocks.Client).On("Get", mock.Anything, "platform/1/snapshot/snapshots/test_identity", "", mock.Anything, mock.Anything, mock.Anything).
		Return(fmt.Errorf("network error")).Once()

	// Call the IsSnapshotExistent function
	result = client.IsSnapshotExistent(context.Background(), "test_identity")

	// Assertions
	assert.False(t, result) // Snapshot fetch failed, so it does not exist

	// Assert expectations on mocks
	client.API.(*mocks.Client).AssertExpectations(t)
}

func TestRemoveSnapshot(t *testing.T) {
	// Clear previous expectations
	client.API.(*mocks.Client).ExpectedCalls = nil

	// Define snapshot ID and name for the test.
	snapshotID := int64(123)
	snapshotName := "test-snapshot"

	// Mock GetSnapshot to return a snapshot from GetIsiSnapshotsResp
	client.API.(*mocks.Client).On("Get", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiSnapshotsResp
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{
				{
					ID:   snapshotID,
					Name: snapshotName,
				},
			},
			Total: 1,
		}
	}).Once()

	// Mock Delete to succeed (no error)
	client.API.(*mocks.Client).On("Delete", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Once()

	// Call RemoveSnapshot
	err := client.RemoveSnapshot(context.Background(), snapshotID, snapshotName)

	// Assert that no error occurred
	assert.Nil(t, err)

	// Assert that the mock expectations were met
	client.API.(*mocks.Client).AssertExpectations(t)

	client.API.(*mocks.Client).On("Get", anyArgs...).Return(fmt.Errorf("not found")).Twice()
	// client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	err = client.RemoveSnapshot(context.Background(), snapshotID, snapshotName)
	assert.NotNil(t, err)
}

func TestCreateSnapshotWithPath(t *testing.T) {
	path := "/path/to/snapshot"
	var snapshotName string

	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Once()
	_, err := client.CreateSnapshotWithPath(context.Background(), path, snapshotName)
	assert.Nil(t, err)
}

func TestGetSnapshotFolderSize(t *testing.T) {
	client := &Client{
		API: new(mocks.Client),
	}

	ctx := context.Background()
	var isiPath, accessZone, name string

	// Mock GetSnapshot to return a snapshot from GetIsiSnapshotsResp
	client.API.(*mocks.Client).On("Get", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{
				{
					ID:   1,
					Name: "test_snapshot",
					Path: "/path/to/snapshot",
				},
			},
			Total:  1,
			Resume: "",
		}
	}).Once()

	// Mock GetZoneByName to return a zone
	client.API.(*mocks.Client).On("Get", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(*apiv1.GetIsiZonesResp)
		*resp = apiv1.GetIsiZonesResp{
			Zones: []*apiv1.IsiZone{
				{
					Name: "zone1",
					Path: "/ifs/data",
				},
			},
		}
	}).Once()

	client.API.(*mocks.Client).On("Get", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.GetIsiVolumeSizeResp)
		*resp = &apiv1.GetIsiVolumeSizeResp{
			AttributeMap: []struct {
				Name string `json:"name"`
				Size int64  `json:"size"`
			}{
				{Name: "test", Size: 12345},
			},
		}
	}).Once()

	// Call GetSnapshotFolderSize
	_, err := client.GetSnapshotFolderSize(ctx, isiPath, name, accessZone)

	// Assert that no error occurred
	assert.Nil(t, err)
}

func TestCopySnapshot(t *testing.T) {
	// Clear previous expectations
	client.API.(*mocks.Client).ExpectedCalls = nil

	snapshotID := int64(123)
	snapshotName := "test-snapshot"

	// Mock GetSnapshot to return a snapshot from GetIsiSnapshotsResp
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiSnapshotsResp
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{
				{
					ID:   snapshotID,
					Name: snapshotName,
				},
			},
			Total: 1,
		}
	}).Once()

	// Mock GetZoneByName to return a zones from GetIsiZonesResp
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiZonesResp
		resp := args.Get(5).(*apiv1.GetIsiZonesResp)
		*resp = apiv1.GetIsiZonesResp{
			Zones: []*apiv1.IsiZone{
				{
					Name: snapshotName,
					Path: "/ifs/data",
				},
			},
		}
	}).Once()

	// Mock CopyIsiSnapshot to return a volumes from IsiVolume
	client.API.(*mocks.Client).On("Put", anyArgs...).Return(nil).Run(nil).Once()

	// Mock GetVolume to return a volumes from GetIsiVolumeAttributesResp
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiVolumeAttributesResp
		resp := args.Get(5).(**apiv1.GetIsiVolumeAttributesResp)
		*resp = &apiv1.GetIsiVolumeAttributesResp{}
	}).Once()

	_, err := client.CopySnapshot(context.Background(), snapshotID, snapshotName, "test-zone", "test-snapshot-copy")
	assert.Nil(t, err)

	// Negative Scenarios
	// Case 1 - Unable to get snapshot
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).Return(errors.New("unable to retrieve snapshot")).Run(nil).Once()
	_, err = client.CopySnapshot(context.Background(), snapshotID, "", "test-zone", "test-snapshot-copy")
	assert.Error(t, err)

	// Case 2 - Unable to get zone
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiSnapshotsResp
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{
				{
					ID:   snapshotID,
					Name: snapshotName,
				},
			},
			Total: 1,
		}
	}).Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).Return(errors.New("unable to retrieve zone")).Run(nil).Once()
	_, err = client.CopySnapshot(context.Background(), snapshotID, snapshotName, "", "test-snapshot-copy")
	assert.Error(t, err)
}

func TestGetSnapshotIsiPath(t *testing.T) {
	// Clear previous expectations
	client.API.(*mocks.Client).ExpectedCalls = nil

	snapshotID := int64(123)
	snapshotName := "test-snapshot"
	isiPath := "/ifs/data"
	accessZone := "test-zone"

	// Mock GetIsiSnapshotByIdentity to return a snapshot from GetIsiSnapshotsResp
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiSnapshotsResp
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{
				{
					ID:   snapshotID,
					Name: snapshotName,
				},
			},
			Total: 1,
		}
	}).Once()

	// Mock GetZoneByName to return a zones from GetIsiZonesResp
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiZonesResp
		resp := args.Get(5).(*apiv1.GetIsiZonesResp)
		*resp = apiv1.GetIsiZonesResp{
			Zones: []*apiv1.IsiZone{
				{
					Name: snapshotName,
					Path: "/ifs/data",
				},
			},
		}
	}).Once()

	_, err := client.GetSnapshotIsiPath(context.Background(), isiPath, "test-snapshot", accessZone)
	assert.Nil(t, err)

	// Negative Scenarios
	// Case 1 - Unable to get Isi Snapshot By Identity
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).Return(errors.New("unable to retrieve snapshot")).Run(nil).Once()
	_, err = client.GetSnapshotIsiPath(context.Background(), isiPath, "", accessZone)
	assert.Error(t, err)

	// Case 2 - Unable to get zone
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiSnapshotsResp
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{
				{
					ID:   snapshotID,
					Name: snapshotName,
				},
			},
			Total: 1,
		}
	}).Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).Return(errors.New("unable to retrieve zone")).Run(nil).Once()
	_, err = client.GetSnapshotIsiPath(context.Background(), isiPath, "test-snapshot", "")
	assert.Error(t, err)

	// Case 3 - when zone.Path and isiPath mismatch
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiSnapshotsResp
		resp := args.Get(5).(**apiv1.GetIsiSnapshotsResp)
		*resp = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{
				{
					ID:   snapshotID,
					Name: snapshotName,
				},
			},
			Total: 1,
		}
	}).Once()

	// Mock GetZoneByName to return a zones from GetIsiZonesResp
	client.API.(*mocks.Client).On("VolumesPath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for GetIsiZonesResp
		resp := args.Get(5).(*apiv1.GetIsiZonesResp)
		*resp = apiv1.GetIsiZonesResp{
			Zones: []*apiv1.IsiZone{
				{
					Name: snapshotName,
					Path: "/ifs/data1",
				},
			},
		}
	}).Once()

	_, err = client.GetSnapshotIsiPath(context.Background(), isiPath, "test-snapshot", accessZone)
	assert.Nil(t, err)
}

// zoneSnapshotNotFound is the error OneFS returns for a snapshot outside the caller's zone.
var zoneSnapshotNotFound = &api.JSONError{
	StatusCode: 404,
	Err:        []api.Error{{Code: "AEC_NOT_FOUND", Message: "Snapshot not found"}},
}

func TestGetIsiSnapshotsWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	var gotPath, gotZone string
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		gotPath = args.String(1)
		params := args.Get(3).(api.OrderedValues)
		gotZone = params.StringGet("zone")
		*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{{ID: 12345, Name: "snap1"}, {ID: 12346, Name: "snap2"}},
		}
	}).Once()

	snapshots, err := client.GetIsiSnapshotsWithZone(defaultCtx, "tenant-a")
	assert.NoError(t, err)
	assert.Len(t, snapshots, 2)
	assert.Equal(t, "platform/27/snapshot/snapshots", gotPath)
	assert.Equal(t, "tenant-a", gotZone)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(zoneSnapshotNotFound).Once()
	snapshots, err = client.GetIsiSnapshotsWithZone(defaultCtx, "tenant-a")
	assert.Nil(t, snapshots)
	assert.Same(t, zoneSnapshotNotFound, err)
}

func TestGetIsiSnapshotWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	var gotPath, gotID, gotZone string
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		gotPath, gotID = args.String(1), args.String(2)
		params := args.Get(3).(api.OrderedValues)
		gotZone = params.StringGet("zone")
		*args.Get(5).(**apiv1.GetIsiSnapshotsResp) = &apiv1.GetIsiSnapshotsResp{
			SnapshotList: []*apiv1.IsiSnapshot{{ID: 12345, Name: "snap1"}},
		}
	}).Once()

	snapshot, err := client.GetIsiSnapshotWithZone(defaultCtx, "snap1", "tenant-a")
	assert.NoError(t, err)
	if assert.NotNil(t, snapshot) {
		assert.Equal(t, int64(12345), snapshot.ID)
	}
	assert.Equal(t, "platform/27/snapshot/snapshots", gotPath)
	assert.Equal(t, "snap1", gotID)
	assert.Equal(t, "tenant-a", gotZone)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(zoneSnapshotNotFound).Once()
	snapshot, err = client.GetIsiSnapshotWithZone(defaultCtx, "12345", "tenant-b")
	assert.Nil(t, snapshot)
	assert.Same(t, zoneSnapshotNotFound, err)
}

func TestCreateIsiSnapshotWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	var gotPath, gotZone string
	var gotBody interface{}
	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
		params := args.Get(3).(api.OrderedValues)
		gotPath, gotZone, gotBody = args.String(1), params.StringGet("zone"), args.Get(5)
		*args.Get(6).(**apiv1.IsiSnapshot) = &apiv1.IsiSnapshot{ID: 12345, Name: "snap1"}
	}).Once()

	snapshot, err := client.CreateIsiSnapshotWithZone(defaultCtx, "/ifs/tenant-a/vol-1", "snap1", "tenant-a")
	assert.NoError(t, err)
	if assert.NotNil(t, snapshot) {
		assert.Equal(t, int64(12345), snapshot.ID)
	}
	assert.Equal(t, "platform/27/snapshot/snapshots", gotPath)
	assert.Equal(t, "tenant-a", gotZone)
	assert.Equal(t, &apiv1.SnapshotPath{Path: "/ifs/tenant-a/vol-1", Name: "snap1"}, gotBody)

	client.API.(*mocks.Client).On("Post", anyArgs...).Return(zoneSnapshotNotFound).Once()
	snapshot, err = client.CreateIsiSnapshotWithZone(defaultCtx, "/ifs/tenant-b/vol-2", "snap2", "tenant-a")
	assert.Nil(t, snapshot)
	assert.Same(t, zoneSnapshotNotFound, err)
}

func TestRemoveIsiSnapshotWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil
	client.API.(*mocks.Client).Calls = nil

	var gotPath, gotID, gotZone string
	client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		params := args.Get(3).(api.OrderedValues)
		gotPath, gotID, gotZone = args.String(1), args.String(2), params.StringGet("zone")
	}).Once()

	err := client.RemoveIsiSnapshotWithZone(defaultCtx, "12345", "tenant-a")
	assert.NoError(t, err)
	assert.Equal(t, "platform/27/snapshot/snapshots", gotPath)
	assert.Equal(t, "12345", gotID)
	assert.Equal(t, "tenant-a", gotZone)
	client.API.(*mocks.Client).AssertNotCalled(t, "Get", anyArgs[0:6]...)

	client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(zoneSnapshotNotFound).Once()
	err = client.RemoveIsiSnapshotWithZone(defaultCtx, "12345", "tenant-b")
	assert.Same(t, zoneSnapshotNotFound, err)
}
