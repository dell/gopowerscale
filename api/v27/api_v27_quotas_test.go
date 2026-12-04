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
	"encoding/json"
	"testing"

	"github.com/dell/gopowerscale/api"
	apiv1 "github.com/dell/gopowerscale/api/v1"
	"github.com/dell/gopowerscale/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// quotaRequest records the routing-relevant arguments of one api.Client call.
type quotaRequest struct {
	path   string
	id     string
	params api.OrderedValues
	body   interface{}
}

// quotaNotFoundErr is the error OneFS returns for a quota outside the caller's zone.
var quotaNotFoundErr = &api.JSONError{
	StatusCode: 404,
	Err:        []api.Error{{Code: "AEC_NOT_FOUND", Message: "Quota not found"}},
}

func TestCreateIsiQuotaWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("posts the quota to the v27 collection with zone", func(t *testing.T) {
		for _, zone := range []string{"tenant-a", "System"} {
			client := &mocks.Client{}
			var got []quotaRequest
			client.On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
				got = append(got, quotaRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues), body: args.Get(5)})
				*args.Get(6).(*apiv1.IsiQuota) = apiv1.IsiQuota{ID: "quota-1"}
			}).Once()

			id, err := CreateIsiQuotaWithZone(ctx, client, "/ifs/tenant-a/vol-1", zone, true, 1000, 800, 600, 86400)

			assert.NoError(t, err)
			assert.Equal(t, "quota-1", id)
			if assert.Len(t, got, 1) {
				assert.Equal(t, "platform/27/quota/quotas", got[0].path)
				assert.Empty(t, got[0].id)
				assert.Equal(t, zone, got[0].params.StringGet("zone"))
				req, ok := got[0].body.(*isiQuotaReqV27)
				if assert.True(t, ok) {
					assert.Equal(t, "/ifs/tenant-a/vol-1", req.Path)
					assert.True(t, req.Container)
					assert.Equal(t, "directory", req.Type)
					// Spec-required POST fields: include_snapshots, path, type.
					assert.False(t, req.IncludeSnapshots)
					assert.True(t, req.Enforced)
					assert.Equal(t, int64(1000), req.Thresholds.Hard)
					assert.Equal(t, int64(800), req.Thresholds.Soft)
					assert.Equal(t, int64(600), req.Thresholds.Advisory)
					assert.Equal(t, int64(86400), req.Thresholds.SoftGrace)
				}
				// The v27 spec deprecates thresholds_include_overhead; the
				// serialized POST body must not carry it.
				raw, mErr := json.Marshal(got[0].body)
				assert.NoError(t, mErr)
				assert.NotContains(t, string(raw), "thresholds_include_overhead")
			}
		}
	})

	t.Run("nils unset soft/advisory/grace thresholds", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{body: args.Get(5)})
			*args.Get(6).(*apiv1.IsiQuota) = apiv1.IsiQuota{ID: "quota-2"}
		}).Once()

		_, err := CreateIsiQuotaWithZone(ctx, client, "/ifs/tenant-a/vol-1", "tenant-a", false, 1000, 0, 0, 0)

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			req := got[0].body.(*isiQuotaReqV27)
			assert.Equal(t, int64(1000), req.Thresholds.Hard)
			assert.Nil(t, req.Thresholds.Soft)
			assert.Nil(t, req.Thresholds.Advisory)
			assert.Nil(t, req.Thresholds.SoftGrace)
			// omitempty: unset soft/advisory/soft_grace are dropped from the
			// serialized body entirely (OneFS leaves them unchanged), not null.
			raw, mErr := json.Marshal(req.Thresholds)
			assert.NoError(t, mErr)
			assert.JSONEq(t, `{"hard":1000}`, string(raw))
		}
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Post", anyArgs...).Return(quotaNotFoundErr).Once()

		id, err := CreateIsiQuotaWithZone(ctx, client, "/ifs/tenant-b/vol-2", "tenant-a", true, 1000, 0, 0, 0)

		assert.Empty(t, id)
		assert.Same(t, quotaNotFoundErr, err)
		client.AssertNumberOfCalls(t, "Post", 1)
	})

	t.Run("empty zone omits the zone parameter (non-zone v27 behavior)", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), params: args.Get(3).(api.OrderedValues)})
			*args.Get(6).(*apiv1.IsiQuota) = apiv1.IsiQuota{ID: "quota-1"}
		}).Once()

		id, err := CreateIsiQuotaWithZone(ctx, client, "/ifs/vol-1", "", true, 1000, 0, 0, 0)

		assert.NoError(t, err)
		assert.Equal(t, "quota-1", id)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/quota/quotas", got[0].path)
			_, hasZone := got[0].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})

	t.Run("rejects an empty path without a request", func(t *testing.T) {
		client := &mocks.Client{}

		id, err := CreateIsiQuotaWithZone(ctx, client, "", "tenant-a", true, 1000, 0, 0, 0)

		assert.Empty(t, id)
		assert.EqualError(t, err, "path cannot be empty")
		client.AssertNotCalled(t, "Post", anyArgs...)
	})
}

func TestGetIsiQuotaWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("sends path and zone on the v27 collection endpoint", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{
				Quotas: []apiv1.IsiQuota{{ID: "quota-1", Path: "/ifs/tenant-a/vol-1"}},
			}
		}).Once()

		quota, err := GetIsiQuotaWithZone(ctx, client, "/ifs/tenant-a/vol-1", "tenant-a")

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/quota/quotas", got[0].path)
			assert.Empty(t, got[0].id)
			assert.Equal(t, "/ifs/tenant-a/vol-1", got[0].params.StringGet("path"))
			assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
		}
		if assert.NotNil(t, quota) {
			assert.Equal(t, "quota-1", quota.ID)
		}
	})

	t.Run("returns an error when no quota is found", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{}}
		}).Once()

		quota, err := GetIsiQuotaWithZone(ctx, client, "/ifs/tenant-a/vol-1", "tenant-a")

		assert.Nil(t, quota)
		assert.Error(t, err)
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(quotaNotFoundErr).Once()

		quota, err := GetIsiQuotaWithZone(ctx, client, "/ifs/tenant-a/vol-1", "tenant-b")

		assert.Nil(t, quota)
		assert.Same(t, quotaNotFoundErr, err)
	})

	t.Run("empty zone sends only the path (non-zone v27 behavior)", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{{ID: "quota-1"}}}
		}).Once()

		quota, err := GetIsiQuotaWithZone(ctx, client, "/ifs/vol-1", "")

		assert.NoError(t, err)
		assert.NotNil(t, quota)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "/ifs/vol-1", got[0].params.StringGet("path"))
			_, hasZone := got[0].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})

	t.Run("rejects an empty path without a request", func(t *testing.T) {
		client := &mocks.Client{}

		quota, err := GetIsiQuotaWithZone(ctx, client, "", "tenant-a")

		assert.Nil(t, quota)
		assert.EqualError(t, err, "path cannot be empty")
		client.AssertNotCalled(t, "Get", anyArgs[0:6]...)
	})
}

func TestGetAllIsiQuotaWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("sends zone on the first request only", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		pages := []*apiv1.IsiQuotaListRespResume{
			{Quotas: []*apiv1.IsiQuota{{ID: "q1"}, {ID: "q2"}}, Resume: "tok1"},
			{Quotas: []*apiv1.IsiQuota{{ID: "q3"}}, Resume: ""},
		}
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(**apiv1.IsiQuotaListRespResume) = pages[len(got)-1]
		}).Twice()

		quotas, err := GetAllIsiQuotaWithZone(ctx, client, "tenant-a")

		assert.NoError(t, err)
		assert.Len(t, quotas, 3)
		if assert.Len(t, got, 2) {
			// First request: zone present, no resume.
			assert.Equal(t, "platform/27/quota/quotas", got[0].path)
			assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
			_, hasResume := got[0].params.StringGetOk("resume")
			assert.False(t, hasResume)
			// Continuation request: resume present, zone NOT repeated. OneFS
			// rejects a resume token sent together with zone (HTTP 400,
			// "...zone not permitted with resume"); the token encodes the zone.
			assert.Equal(t, "tok1", got[1].params.StringGet("resume"))
			_, hasZone := got[1].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})

	t.Run("returns the PowerScale error unchanged on the first page", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(quotaNotFoundErr).Once()

		quotas, err := GetAllIsiQuotaWithZone(ctx, client, "tenant-a")

		assert.Nil(t, quotas)
		assert.Same(t, quotaNotFoundErr, err)
		client.AssertNumberOfCalls(t, "Get", 1)
	})

	t.Run("returns a continuation-page error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			*args.Get(5).(**apiv1.IsiQuotaListRespResume) = &apiv1.IsiQuotaListRespResume{
				Quotas: []*apiv1.IsiQuota{{ID: "q1"}}, Resume: "tok1",
			}
		}).Once()
		client.On("Get", anyArgs[0:6]...).Return(quotaNotFoundErr).Once()

		quotas, err := GetAllIsiQuotaWithZone(ctx, client, "tenant-a")

		assert.Nil(t, quotas)
		assert.Same(t, quotaNotFoundErr, err)
	})

	t.Run("empty zone omits the zone parameter on the first request", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(**apiv1.IsiQuotaListRespResume) = &apiv1.IsiQuotaListRespResume{
				Quotas: []*apiv1.IsiQuota{{ID: "q1"}},
			}
		}).Once()

		quotas, err := GetAllIsiQuotaWithZone(ctx, client, "")

		assert.NoError(t, err)
		assert.Len(t, quotas, 1)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/quota/quotas", got[0].path)
			_, hasZone := got[0].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})
}

func TestGetIsiQuotaByIDWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("sends zone on the v27 item endpoint", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{
				Quotas: []apiv1.IsiQuota{{ID: "quota-1"}},
			}
		}).Once()

		quota, err := GetIsiQuotaByIDWithZone(ctx, client, "quota-1", "tenant-a")

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/quota/quotas", got[0].path)
			assert.Equal(t, "quota-1", got[0].id)
			assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
		}
		if assert.NotNil(t, quota) {
			assert.Equal(t, "quota-1", quota.ID)
		}
	})

	t.Run("returns an error when no quota is found", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{}}
		}).Once()

		quota, err := GetIsiQuotaByIDWithZone(ctx, client, "quota-1", "tenant-a")

		assert.Nil(t, quota)
		assert.Error(t, err)
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Get", anyArgs[0:6]...).Return(quotaNotFoundErr).Once()

		quota, err := GetIsiQuotaByIDWithZone(ctx, client, "quota-1", "tenant-b")

		assert.Nil(t, quota)
		assert.Same(t, quotaNotFoundErr, err)
	})

	t.Run("empty zone omits the zone parameter (non-zone v27 behavior)", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{id: args.String(2), params: args.Get(3).(api.OrderedValues)})
			*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{{ID: "quota-1"}}}
		}).Once()

		quota, err := GetIsiQuotaByIDWithZone(ctx, client, "quota-1", "")

		assert.NoError(t, err)
		assert.NotNil(t, quota)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "quota-1", got[0].id)
			_, hasZone := got[0].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})

	t.Run("rejects an empty id without a request", func(t *testing.T) {
		client := &mocks.Client{}

		quota, err := GetIsiQuotaByIDWithZone(ctx, client, "", "tenant-a")

		assert.Nil(t, quota)
		assert.EqualError(t, err, "quota id cannot be empty")
		client.AssertNotCalled(t, "Get", anyArgs[0:6]...)
	})
}

func TestUpdateIsiQuotaHardThresholdByIDWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("puts the full threshold set to the v27 item with zone", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues), body: args.Get(5)})
		}).Once()

		err := UpdateIsiQuotaHardThresholdByIDWithZone(ctx, client, "quota-1", "tenant-a", 1000, 800, 600, 86400)

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/quota/quotas", got[0].path)
			assert.Equal(t, "quota-1", got[0].id)
			assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
			req, ok := got[0].body.(*isiUpdateQuotaReqV27)
			if assert.True(t, ok) {
				assert.Equal(t, int64(1000), req.Thresholds.Hard)
				assert.Equal(t, int64(800), req.Thresholds.Soft)
				assert.Equal(t, int64(600), req.Thresholds.Advisory)
				assert.Equal(t, int64(86400), req.Thresholds.SoftGrace)
			}
		}
	})

	t.Run("nils unset soft/advisory/grace but always keeps hard", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{body: args.Get(5)})
		}).Once()

		err := UpdateIsiQuotaHardThresholdByIDWithZone(ctx, client, "quota-1", "tenant-a", 1000, 0, 0, 0)

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			req := got[0].body.(*isiUpdateQuotaReqV27)
			assert.Equal(t, int64(1000), req.Thresholds.Hard)
			assert.Nil(t, req.Thresholds.Soft)
			assert.Nil(t, req.Thresholds.Advisory)
			assert.Nil(t, req.Thresholds.SoftGrace)
			// omitempty: a resize omits unset soft/advisory/soft_grace so OneFS
			// leaves the existing values unchanged (never cleared to null).
			raw, mErr := json.Marshal(req.Thresholds)
			assert.NoError(t, mErr)
			assert.JSONEq(t, `{"hard":1000}`, string(raw))
		}
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Put", anyArgs...).Return(quotaNotFoundErr).Once()

		err := UpdateIsiQuotaHardThresholdByIDWithZone(ctx, client, "quota-1", "tenant-b", 1000, 0, 0, 0)

		assert.Same(t, quotaNotFoundErr, err)
	})

	t.Run("empty zone omits the zone parameter (non-zone v27 behavior)", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{id: args.String(2), params: args.Get(3).(api.OrderedValues)})
		}).Once()

		err := UpdateIsiQuotaHardThresholdByIDWithZone(ctx, client, "quota-1", "", 1000, 0, 0, 0)

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "quota-1", got[0].id)
			_, hasZone := got[0].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})

	t.Run("rejects an empty id without a request", func(t *testing.T) {
		client := &mocks.Client{}

		err := UpdateIsiQuotaHardThresholdByIDWithZone(ctx, client, "", "tenant-a", 1000, 0, 0, 0)

		assert.EqualError(t, err, "quota id cannot be empty")
		client.AssertNotCalled(t, "Put", anyArgs...)
	})
}

func TestUpdateIsiQuotaThresholdsByIDWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("puts all supplied thresholds to the v27 item with zone and no hard key", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues), body: args.Get(5)})
		}).Once()

		err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "quota-1", "tenant-a", map[string]interface{}{
			"SoftLimit": int64(800), "AdvisoryLimit": int64(600), "SoftGracePrd": int64(86400),
		})

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "platform/27/quota/quotas", got[0].path)
			assert.Equal(t, "quota-1", got[0].id)
			assert.Equal(t, "tenant-a", got[0].params.StringGet("zone"))
			body := got[0].body.(map[string]interface{})
			// The modify path never sends "hard"; the serialized body carries
			// only the supplied soft/advisory/soft_grace keys.
			raw, mErr := json.Marshal(body)
			assert.NoError(t, mErr)
			assert.JSONEq(t, `{"thresholds":{"soft":800,"advisory":600,"soft_grace":86400}}`, string(raw))
		}
	})

	// Nitesh Issue 1 / verified on OneFS 9.17 (10.224.11.30): a ModifyVolume
	// that sets only AdvisoryLimit must send ONLY advisory; soft and soft_grace
	// must be absent from the body so OneFS leaves them unchanged. The old
	// always-send-all contract sent soft:null/soft_grace:null, which the live
	// cluster confirmed clears those thresholds.
	t.Run("sends only the supplied keys and omits the rest (leaves others unchanged)", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{body: args.Get(5)})
		}).Once()

		err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "quota-1", "tenant-a", map[string]interface{}{
			"AdvisoryLimit": int64(600),
		})

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			raw, mErr := json.Marshal(got[0].body.(map[string]interface{}))
			assert.NoError(t, mErr)
			// Only advisory is present — soft and soft_grace are NOT in the body.
			assert.JSONEq(t, `{"thresholds":{"advisory":600}}`, string(raw))
		}
	})

	t.Run("sends explicit null to clear a supplied zero/nil threshold", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			value interface{}
		}{
			{"zero int64", int64(0)},
			{"nil", nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				client := &mocks.Client{}
				var got []quotaRequest
				client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
					got = append(got, quotaRequest{body: args.Get(5)})
				}).Once()

				err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "quota-1", "tenant-a", map[string]interface{}{
					"AdvisoryLimit": tc.value,
				})

				assert.NoError(t, err)
				if assert.Len(t, got, 1) {
					raw, mErr := json.Marshal(got[0].body.(map[string]interface{}))
					assert.NoError(t, mErr)
					// The supplied key is sent as explicit null so OneFS clears it.
					assert.JSONEq(t, `{"thresholds":{"advisory":null}}`, string(raw))
				}
			})
		}
	})

	t.Run("rejects an unsupported param key without a request", func(t *testing.T) {
		client := &mocks.Client{}

		err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "quota-1", "tenant-a", map[string]interface{}{
			"HardLimit": int64(1000),
		})

		assert.EqualError(t, err, "unsupported param key: HardLimit")
		client.AssertNotCalled(t, "Put", anyArgs...)
	})

	t.Run("rejects a non-int64 param value without a request", func(t *testing.T) {
		client := &mocks.Client{}

		err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "quota-1", "tenant-a", map[string]interface{}{
			"SoftLimit": "800",
		})

		assert.EqualError(t, err, "SoftLimit must be int64 or nil, got string")
		client.AssertNotCalled(t, "Put", anyArgs...)
	})

	t.Run("returns the PowerScale error unchanged", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Put", anyArgs...).Return(quotaNotFoundErr).Once()

		err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "quota-1", "tenant-b", map[string]interface{}{
			"AdvisoryLimit": int64(600),
		})

		assert.Same(t, quotaNotFoundErr, err)
	})

	t.Run("empty zone omits the zone parameter (non-zone v27 behavior)", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{id: args.String(2), params: args.Get(3).(api.OrderedValues)})
		}).Once()

		err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "quota-1", "", map[string]interface{}{
			"AdvisoryLimit": int64(600),
		})

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "quota-1", got[0].id)
			_, hasZone := got[0].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})

	t.Run("rejects an empty id without a request", func(t *testing.T) {
		client := &mocks.Client{}

		err := UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "", "tenant-a", map[string]interface{}{
			"AdvisoryLimit": int64(600),
		})

		assert.EqualError(t, err, "quota id cannot be empty")
		client.AssertNotCalled(t, "Put", anyArgs...)
	})
}

func TestDeleteIsiQuotaByIDWithZone(t *testing.T) {
	ctx := context.Background()

	t.Run("deletes the v27 item with zone", func(t *testing.T) {
		for _, zone := range []string{"tenant-a", "System"} {
			client := &mocks.Client{}
			var got []quotaRequest
			client.On("Delete", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				got = append(got, quotaRequest{path: args.String(1), id: args.String(2), params: args.Get(3).(api.OrderedValues)})
			}).Once()

			err := DeleteIsiQuotaByIDWithZone(ctx, client, "quota-1", zone)

			assert.NoError(t, err)
			if assert.Len(t, got, 1) {
				assert.Equal(t, "platform/27/quota/quotas", got[0].path)
				assert.Equal(t, "quota-1", got[0].id)
				assert.Equal(t, zone, got[0].params.StringGet("zone"))
			}
		}
	})

	t.Run("returns the PowerScale error unchanged and never retries", func(t *testing.T) {
		client := &mocks.Client{}
		client.On("Delete", anyArgs[0:6]...).Return(quotaNotFoundErr).Once()

		err := DeleteIsiQuotaByIDWithZone(ctx, client, "quota-1", "tenant-b")

		assert.Same(t, quotaNotFoundErr, err)
		client.AssertNumberOfCalls(t, "Delete", 1)
	})

	t.Run("empty zone omits the zone parameter (non-zone v27 behavior)", func(t *testing.T) {
		client := &mocks.Client{}
		var got []quotaRequest
		client.On("Delete", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
			got = append(got, quotaRequest{id: args.String(2), params: args.Get(3).(api.OrderedValues)})
		}).Once()

		err := DeleteIsiQuotaByIDWithZone(ctx, client, "quota-1", "")

		assert.NoError(t, err)
		if assert.Len(t, got, 1) {
			assert.Equal(t, "quota-1", got[0].id)
			_, hasZone := got[0].params.StringGetOk("zone")
			assert.False(t, hasZone)
		}
	})

	t.Run("rejects an empty id without a request", func(t *testing.T) {
		// An empty id would address the collection endpoint, which bulk-deletes
		// quotas, so it must never reach PowerScale.
		client := &mocks.Client{}

		err := DeleteIsiQuotaByIDWithZone(ctx, client, "", "tenant-a")

		assert.EqualError(t, err, "quota id cannot be empty")
		client.AssertNotCalled(t, "Delete", anyArgs[0:6]...)
	})
}

// TestV27QuotaZonePassthrough is a regression check that every v27 quota method
// forwards the access-zone value to the wire verbatim, whether it is the
// built-in "System" zone or an arbitrary tenant zone, with no normalization.
func TestV27QuotaZonePassthrough(t *testing.T) {
	ctx := context.Background()

	for _, zone := range []string{"System", "tenant-a", "Zone_With-Mixed.Chars"} {
		t.Run(zone, func(t *testing.T) {
			// Get-by-path
			client := &mocks.Client{}
			var getParams api.OrderedValues
			client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				getParams = args.Get(3).(api.OrderedValues)
				*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{{ID: "q"}}}
			}).Once()
			_, err := GetIsiQuotaWithZone(ctx, client, "/ifs/vol", zone)
			assert.NoError(t, err)
			assert.Equal(t, zone, getParams.StringGet("zone"))

			// Get-all (first page)
			client = &mocks.Client{}
			var allParams api.OrderedValues
			client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				allParams = args.Get(3).(api.OrderedValues)
				*args.Get(5).(**apiv1.IsiQuotaListRespResume) = &apiv1.IsiQuotaListRespResume{}
			}).Once()
			_, err = GetAllIsiQuotaWithZone(ctx, client, zone)
			assert.NoError(t, err)
			assert.Equal(t, zone, allParams.StringGet("zone"))

			// Get-by-ID
			client = &mocks.Client{}
			var byIDParams api.OrderedValues
			client.On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
				byIDParams = args.Get(3).(api.OrderedValues)
				*args.Get(5).(*apiv1.IsiQuotaListResp) = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{{ID: "q"}}}
			}).Once()
			_, err = GetIsiQuotaByIDWithZone(ctx, client, "q", zone)
			assert.NoError(t, err)
			assert.Equal(t, zone, byIDParams.StringGet("zone"))

			// Hard-threshold update
			client = &mocks.Client{}
			var putParams api.OrderedValues
			client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
				putParams = args.Get(3).(api.OrderedValues)
			}).Once()
			err = UpdateIsiQuotaHardThresholdByIDWithZone(ctx, client, "q", zone, 1000, 0, 0, 0)
			assert.NoError(t, err)
			assert.Equal(t, zone, putParams.StringGet("zone"))

			// Thresholds-only update
			client = &mocks.Client{}
			var thrParams api.OrderedValues
			client.On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
				thrParams = args.Get(3).(api.OrderedValues)
			}).Once()
			err = UpdateIsiQuotaThresholdsByIDWithZone(ctx, client, "q", zone, map[string]interface{}{"SoftLimit": int64(800)})
			assert.NoError(t, err)
			assert.Equal(t, zone, thrParams.StringGet("zone"))
		})
	}
}
