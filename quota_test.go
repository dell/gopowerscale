/*
Copyright (c) 2022-2026 Dell Inc. or its subsidiaries. All Rights Reserved.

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
	"fmt"
	"testing"

	"github.com/dell/gopowerscale/api"
	apiv1 "github.com/dell/gopowerscale/api/v1"
	"github.com/dell/gopowerscale/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	quotaSize                              = int64(1234567)
	softLimit, advisoryLimit, softGracePrd int64
	quotaID, name, zone                    string
	resume                                 string
	ID                                     string
	size                                   int64 = 22345000
	container                              bool
)

func TestGetQuota(t *testing.T) {
	client.API.(*mocks.Client).On("VolumePath", anyArgs[0:6]...).Return("").Once()
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(*apiv1.IsiQuotaListResp)
		*resp = apiv1.IsiQuotaListResp{
			Quotas: []apiv1.IsiQuota{{}},
		}
	}).Once()
	_, err := client.GetQuota(defaultCtx, volumeName)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("VolumePath", anyArgs[0:6]...).Return("").Once()
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetQuota(defaultCtx, volumeName)
	assert.NotNil(t, err)
}

func TestGetAllQuotas(t *testing.T) {
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.IsiQuotaListRespResume)
		*resp = &apiv1.IsiQuotaListRespResume{
			Quotas: []*apiv1.IsiQuota{},
			Resume: "",
		}
	}).Once()
	_, err := client.GetAllQuotas(defaultCtx)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetAllQuotas(defaultCtx)
	assert.NotNil(t, err)
}

func TestGetQuotasWithResume(t *testing.T) {
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(*apiv1.IsiQuotaListRespResume)
		*resp = apiv1.IsiQuotaListRespResume{
			Quotas: []*apiv1.IsiQuota{},
			Resume: "",
		}
	}).Once()
	_, err = client.GetQuotasWithResume(defaultCtx, resume)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetQuotasWithResume(defaultCtx, resume)
	assert.NotNil(t, err)
}

func TestGetQuotaByID(t *testing.T) {
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(*apiv1.IsiQuotaListResp)
		*resp = apiv1.IsiQuotaListResp{
			Quotas: []apiv1.IsiQuota{{}},
		}
	}).Once()

	_, err = client.GetQuotaByID(defaultCtx, ID)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetQuotaByID(defaultCtx, ID)
	assert.NotNil(t, err)
}

func TestGetQuotawithPath(t *testing.T) {
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(*apiv1.IsiQuotaListResp)
		*resp = apiv1.IsiQuotaListResp{
			Quotas: []apiv1.IsiQuota{{}},
		}
	}).Once()

	_, err = client.GetQuotaWithPath(defaultCtx, ID)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetQuotaWithPath(defaultCtx, ID)
	assert.NotNil(t, err)
}

func TestCreateQuota(t *testing.T) {
	client.API.(*mocks.Client).On("VolumePath", anyArgs[0:6]...).Return("").Once()
	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Once()
	_, err = client.CreateQuota(defaultCtx, quotaID, container, size, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)
}

func TestCreateQuotaWithPath(t *testing.T) {
	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Once()
	_, err = client.CreateQuotaWithPath(defaultCtx, quotaID, container, size, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)
}

func TestSetQuotaSize(t *testing.T) {
	client.API.(*mocks.Client).On("VolumePath", anyArgs[0:6]...).Return("").Once()
	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Once()
	_, err = client.SetQuotaSize(defaultCtx, name, size, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)
}

func TestUpdateQuotaSizeByID(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	updatedQuotaSize := int64(22345000)
	var softLimit, advisoryLimit, softGracePrd int64

	client.API.(*mocks.Client).On("Put", anyArgs...).Return(nil).Once()
	err = client.UpdateQuotaSizeByID(defaultCtx, quotaID, updatedQuotaSize, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Put", anyArgs...).Return(fmt.Errorf("not found")).Once()
	err = client.UpdateQuotaSizeByID(defaultCtx, quotaID, updatedQuotaSize, softLimit, advisoryLimit, softGracePrd)
	assert.NotNil(t, err)
}

func TestUpdateQuotaSize(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	updatedQuotaSize := int64(22345000)
	quotaPath := "/platform/1/quota/quotas/" + quotaID
	var softLimit, advisoryLimit, softGracePrd int64

	client.API.(*mocks.Client).On("VolumePath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).
		Return(nil).Run(func(args mock.Arguments) {
		// Create a response for IsiQuotaListResp
		resp := args.Get(5).(*apiv1.IsiQuotaListResp)
		*resp = apiv1.IsiQuotaListResp{
			Quotas: []apiv1.IsiQuota{{
				ID: quotaID,
			}},
		}
	}).Once()
	client.API.(*mocks.Client).On("Put", anyArgs...).Return(nil).Once()
	err = client.UpdateQuotaSize(defaultCtx, quotaPath, updatedQuotaSize, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("VolumePath", anyArgs...).Return("/ifs/data").Once()
	client.API.(*mocks.Client).On("Get", anyArgs...).Return(nil).Run(nil).Once()
	client.API.(*mocks.Client).On("Put", anyArgs...).Return(fmt.Errorf("not found")).Once()
	err = client.UpdateQuotaSize(defaultCtx, quotaPath, updatedQuotaSize, softLimit, advisoryLimit, softGracePrd)
	assert.NotNil(t, err)
}

func TestModifyQuotaByID(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	// anyArgsExt extends anyArgs with one more mock.Anything for the 8th parameter
	anyArgsExt := append(anyArgs, mock.Anything)

	// Test modifying AdvisoryLimit
	t.Run("ModifyAdvisoryLimit", func(t *testing.T) {
		params := map[string]interface{}{
			"AdvisoryLimit": int64(10737418240),
		}
		client.API.(*mocks.Client).On("DoWithHeaders", anyArgsExt...).Return(nil).Once()
		err := client.ModifyQuotaByID(defaultCtx, quotaID, params)
		assert.Nil(t, err)
	})

	// Test modifying SoftLimit
	t.Run("ModifySoftLimit", func(t *testing.T) {
		params := map[string]interface{}{
			"SoftLimit": int64(21474836480),
		}
		client.API.(*mocks.Client).On("DoWithHeaders", anyArgsExt...).Return(nil).Once()
		err := client.ModifyQuotaByID(defaultCtx, quotaID, params)
		assert.Nil(t, err)
	})

	// Test modifying SoftGracePeriod
	t.Run("ModifySoftGracePeriod", func(t *testing.T) {
		params := map[string]interface{}{
			"SoftGracePrd": int64(604800),
		}
		client.API.(*mocks.Client).On("DoWithHeaders", anyArgsExt...).Return(nil).Once()
		err := client.ModifyQuotaByID(defaultCtx, quotaID, params)
		assert.Nil(t, err)
	})

	// Test modifying multiple parameters
	t.Run("ModifyMultipleParams", func(t *testing.T) {
		params := map[string]interface{}{
			"AdvisoryLimit": int64(10737418240),
			"SoftLimit":     int64(21474836480),
			"SoftGracePrd":  int64(604800),
		}
		client.API.(*mocks.Client).On("DoWithHeaders", anyArgsExt...).Return(nil).Once()
		err := client.ModifyQuotaByID(defaultCtx, quotaID, params)
		assert.Nil(t, err)
	})

	// Test error case
	t.Run("ModifyQuotaError", func(t *testing.T) {
		params := map[string]interface{}{
			"AdvisoryLimit": int64(10737418240),
		}
		client.API.(*mocks.Client).On("DoWithHeaders", anyArgsExt...).Return(fmt.Errorf("backend error")).Once()
		err := client.ModifyQuotaByID(defaultCtx, quotaID, params)
		assert.NotNil(t, err)
	})
}

func TestClearQuota(t *testing.T) {
	client.API.(*mocks.Client).On("VolumePath", anyArgs[0:6]...).Return("").Once()
	client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(nil).Once()
	err = client.ClearQuota(defaultCtx, volumeName)
	assert.Nil(t, err)
}

func TestClearQuotaWithPath(t *testing.T) {
	client.API.(*mocks.Client).On("Delete", anyArgs...).Return(nil).Once()
	err = client.ClearQuotaWithPath(defaultCtx, volumeName)
	assert.Nil(t, err)
}

func TestClearQuotaByIDWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(nil).Once()
	err := client.ClearQuotaByIDWithZone(defaultCtx, "quota-1", "tenant-a")
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	err = client.ClearQuotaByIDWithZone(defaultCtx, "quota-1", "tenant-a")
	assert.NotNil(t, err)
}

func TestClearQuotaByID(t *testing.T) {
	client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(nil).Once()
	err := client.ClearQuotaByID(defaultCtx, quotaID)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Delete", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	err = client.ClearQuotaByID(defaultCtx, quotaID)
	assert.NotNil(t, err)
}

func TestCreateQuotaWithPathAndZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(6).(*apiv1.IsiQuota)
		*resp = apiv1.IsiQuota{ID: "quota-1"}
	}).Once()
	id, err := client.CreateQuotaWithPathAndZone(defaultCtx, "/ifs/tenant-a/vol-1", "tenant-a", container, size, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)
	assert.Equal(t, "quota-1", id)

	client.API.(*mocks.Client).On("Post", anyArgs...).Return(fmt.Errorf("backend error")).Once()
	_, err = client.CreateQuotaWithPathAndZone(defaultCtx, "/ifs/tenant-a/vol-1", "tenant-a", container, size, softLimit, advisoryLimit, softGracePrd)
	assert.NotNil(t, err)

	// AC-006: empty zone -> v27 request with the zone parameter omitted.
	var emptyZoneParams api.OrderedValues
	client.API.(*mocks.Client).On("Post", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
		emptyZoneParams = args.Get(3).(api.OrderedValues)
		resp := args.Get(6).(*apiv1.IsiQuota)
		*resp = apiv1.IsiQuota{ID: "quota-2"}
	}).Once()
	id, err = client.CreateQuotaWithPathAndZone(defaultCtx, "/ifs/vol-1", "", container, size, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)
	assert.Equal(t, "quota-2", id)
	_, hasZone := emptyZoneParams.StringGetOk("zone")
	assert.False(t, hasZone)
}

func TestGetQuotaWithPathAndZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(*apiv1.IsiQuotaListResp)
		*resp = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{{ID: "quota-1"}}}
	}).Once()
	q, err := client.GetQuotaWithPathAndZone(defaultCtx, "/ifs/tenant-a/vol-1", "tenant-a")
	assert.Nil(t, err)
	assert.NotNil(t, q)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetQuotaWithPathAndZone(defaultCtx, "/ifs/tenant-a/vol-1", "tenant-a")
	assert.NotNil(t, err)
}

func TestGetAllQuotasWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(**apiv1.IsiQuotaListRespResume)
		*resp = &apiv1.IsiQuotaListRespResume{Quotas: []*apiv1.IsiQuota{{ID: "quota-1"}}, Resume: ""}
	}).Once()
	list, err := client.GetAllQuotasWithZone(defaultCtx, "tenant-a")
	assert.Nil(t, err)
	assert.Len(t, list, 1)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetAllQuotasWithZone(defaultCtx, "tenant-a")
	assert.NotNil(t, err)
}

func TestGetQuotaByIDWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Run(func(args mock.Arguments) {
		resp := args.Get(5).(*apiv1.IsiQuotaListResp)
		*resp = apiv1.IsiQuotaListResp{Quotas: []apiv1.IsiQuota{{ID: "quota-1"}}}
	}).Once()
	q, err := client.GetQuotaByIDWithZone(defaultCtx, "quota-1", "tenant-a")
	assert.Nil(t, err)
	assert.NotNil(t, q)

	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(fmt.Errorf("not found")).Once()
	_, err = client.GetQuotaByIDWithZone(defaultCtx, "quota-1", "tenant-a")
	assert.NotNil(t, err)
}

func TestUpdateQuotaSizeByIDWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	client.API.(*mocks.Client).On("Put", anyArgs...).Return(nil).Once()
	err := client.UpdateQuotaSizeByIDWithZone(defaultCtx, "quota-1", "tenant-a", size, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Put", anyArgs...).Return(fmt.Errorf("not found")).Once()
	err = client.UpdateQuotaSizeByIDWithZone(defaultCtx, "quota-1", "tenant-a", size, softLimit, advisoryLimit, softGracePrd)
	assert.NotNil(t, err)

	// AC-006: empty zone -> v27 PUT with the zone parameter omitted.
	var emptyZoneParams api.OrderedValues
	client.API.(*mocks.Client).On("Put", anyArgs...).Return(nil).Run(func(args mock.Arguments) {
		emptyZoneParams = args.Get(3).(api.OrderedValues)
	}).Once()
	err = client.UpdateQuotaSizeByIDWithZone(defaultCtx, "quota-1", "", size, softLimit, advisoryLimit, softGracePrd)
	assert.Nil(t, err)
	_, hasZone := emptyZoneParams.StringGetOk("zone")
	assert.False(t, hasZone)
}

func TestUpdateQuotaThresholdsByIDWithZone(t *testing.T) {
	client.API.(*mocks.Client).ExpectedCalls = nil

	params := map[string]interface{}{
		"SoftLimit": softLimit, "AdvisoryLimit": advisoryLimit, "SoftGracePrd": softGracePrd,
	}

	client.API.(*mocks.Client).On("Put", anyArgs...).Return(nil).Once()
	err := client.UpdateQuotaThresholdsByIDWithZone(defaultCtx, "quota-1", "tenant-a", params)
	assert.Nil(t, err)

	client.API.(*mocks.Client).On("Put", anyArgs...).Return(fmt.Errorf("not found")).Once()
	err = client.UpdateQuotaThresholdsByIDWithZone(defaultCtx, "quota-1", "tenant-a", params)
	assert.NotNil(t, err)
}

func TestIsQuotaLicenseActivated(t *testing.T) {
	client.API.(*mocks.Client).On("Get", anyArgs[0:6]...).Return(nil).Once()
	_, err := client.IsQuotaLicenseActivated(defaultCtx)
	assert.Nil(t, err)
}
