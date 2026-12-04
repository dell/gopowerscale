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
	"context"

	api "github.com/dell/gopowerscale/api/v1"
	apiv27 "github.com/dell/gopowerscale/api/v27"
	apiV5 "github.com/dell/gopowerscale/api/v5"
)

// Quota maps to an Isilon filesystem quota.
type Quota *api.IsiQuota

// QuotaList maps to a set of quotas
type QuotaList []*api.IsiQuota

// QuotaResp returns a quota response with resume field
type QuotaResp *api.IsiQuotaListRespResume

// GetQuota returns a specific quota by volume name
func (c *Client) GetQuota(ctx context.Context, name string) (Quota, error) {
	quota, err := api.GetIsiQuota(ctx, c.API, c.API.VolumePath(name))
	if err != nil {
		return nil, err
	}

	return quota, nil
}

// GetAllQuotas returns all quotas on the cluster
func (c *Client) GetAllQuotas(ctx context.Context) (QuotaList, error) {
	quotas, err := api.GetAllIsiQuota(ctx, c.API)
	if err != nil {
		return nil, err
	}

	return quotas, nil
}

// GetQuotasWithResume returns a list of quota with resume field
func (c *Client) GetQuotasWithResume(ctx context.Context, resume string) (QuotaResp, error) {
	quotas, err := api.GetIsiQuotaWithResume(ctx, c.API, resume)
	if err != nil {
		return nil, err
	}

	return quotas, nil
}

// GetQuotaByID returns a specific quota by ID
func (c *Client) GetQuotaByID(ctx context.Context, ID string) (Quota, error) {
	quota, err := api.GetIsiQuotaByID(ctx, c.API, ID)
	if err != nil {
		return nil, err
	}

	return quota, nil
}

// GetQuotaWithPath returns a specific quota by path
func (c *Client) GetQuotaWithPath(ctx context.Context, path string) (Quota, error) {
	quota, err := api.GetIsiQuota(ctx, c.API, path)
	if err != nil {
		return nil, err
	}

	return quota, nil
}

// TODO: Add a means to set/update more fields of the quota

// CreateQuota creates a new hard directory quota with the specified size
// and container option
func (c *Client) CreateQuota(
	ctx context.Context, name string, container bool, size, softLimit, advisoryLimit, softGracePrd int64,
) (string, error) {
	return api.CreateIsiQuota(
		ctx, c.API, c.API.VolumePath(name), container, size, softLimit, advisoryLimit, softGracePrd)
}

// CreateQuotaWithPath creates a new hard directory quota with the specified size
// and container option
func (c *Client) CreateQuotaWithPath(
	ctx context.Context, path string, container bool, size, softLimit, advisoryLimit, softGracePrd int64,
) (string, error) {
	return api.CreateIsiQuota(
		ctx, c.API, path, container, size, softLimit, advisoryLimit, softGracePrd)
}

// SetQuotaSize sets the max size (hard threshold) of a quota for a volume
func (c *Client) SetQuotaSize(
	ctx context.Context, name string, size, softLimit, advisoryLimit, softGracePrd int64,
) (string, error) {
	return api.SetIsiQuotaHardThreshold(
		ctx, c.API, c.API.VolumePath(name), size, softLimit, advisoryLimit, softGracePrd)
}

// UpdateQuotaSize modifies the max size (hard threshold) of a quota for a volume
func (c *Client) UpdateQuotaSize(
	ctx context.Context, name string, size, softLimit, advisoryLimit, softGracePrd int64,
) error {
	return api.UpdateIsiQuotaHardThreshold(
		ctx, c.API, c.API.VolumePath(name), size, softLimit, advisoryLimit, softGracePrd)
}

// UpdateQuotaSizeByID modifies the max size (hard threshold) of a quota for a volume
func (c *Client) UpdateQuotaSizeByID(
	ctx context.Context, ID string, size, softLimit, advisoryLimit, softGracePrd int64,
) error {
	return api.UpdateIsiQuotaHardThresholdByID(
		ctx, c.API, ID, size, softLimit, advisoryLimit, softGracePrd)
}

// ModifyQuotaByID modifies specific quota parameters using PUT (CSI 1.12 ControllerModifyVolume)
// This only updates the provided parameters without affecting others
// params is a map of parameter names to values (e.g., {"AdvisoryLimit": 1073741824})
func (c *Client) ModifyQuotaByID(
	ctx context.Context, ID string, params map[string]interface{},
) error {
	return api.ModifyIsiQuotaByID(ctx, c.API, ID, params)
}

// ClearQuota removes the quota from a volume
func (c *Client) ClearQuota(ctx context.Context, name string) error {
	return api.DeleteIsiQuota(ctx, c.API, c.API.VolumePath(name))
}

// ClearQuotaWithPath removes the quota from a volume with IsiPath as a parameter
func (c *Client) ClearQuotaWithPath(ctx context.Context, path string) error {
	return api.DeleteIsiQuota(ctx, c.API, path)
}

// ClearQuotaByID removes the quota from a volume by quota id
func (c *Client) ClearQuotaByID(ctx context.Context, id string) error {
	return api.DeleteIsiQuotaByID(ctx, c.API, id)
}

// CreateQuotaWithPathAndZone creates a directory quota on path in the given
// access zone using the OneFS 9.16.0+ (PAPI v27) zone-aware quota endpoint.
func (c *Client) CreateQuotaWithPathAndZone(
	ctx context.Context, path, zone string, container bool, size, softLimit, advisoryLimit, softGracePrd int64,
) (string, error) {
	return apiv27.CreateIsiQuotaWithZone(
		ctx, c.API, path, zone, container, size, softLimit, advisoryLimit, softGracePrd)
}

// GetQuotaWithPathAndZone returns the quota for a path scoped to the given
// access zone using the v27 zone-aware quota endpoint.
func (c *Client) GetQuotaWithPathAndZone(ctx context.Context, path, zone string) (Quota, error) {
	quota, err := apiv27.GetIsiQuotaWithZone(ctx, c.API, path, zone)
	if err != nil {
		return nil, err
	}
	return quota, nil
}

// GetAllQuotasWithZone returns all quotas visible in the given access zone
// using the v27 zone-aware quota endpoint.
func (c *Client) GetAllQuotasWithZone(ctx context.Context, zone string) (QuotaList, error) {
	quotas, err := apiv27.GetAllIsiQuotaWithZone(ctx, c.API, zone)
	if err != nil {
		return nil, err
	}
	return quotas, nil
}

// GetQuotaByIDWithZone returns a specific quota by ID scoped to the given access
// zone using the v27 zone-aware quota endpoint.
func (c *Client) GetQuotaByIDWithZone(ctx context.Context, id, zone string) (Quota, error) {
	quota, err := apiv27.GetIsiQuotaByIDWithZone(ctx, c.API, id, zone)
	if err != nil {
		return nil, err
	}
	return quota, nil
}

// UpdateQuotaSizeByIDWithZone modifies the max size (hard threshold) of a quota
// by ID in the given access zone using the v27 endpoint, carrying the full
// hard/soft/advisory/grace set so no threshold is dropped.
func (c *Client) UpdateQuotaSizeByIDWithZone(
	ctx context.Context, id, zone string, size, softLimit, advisoryLimit, softGracePrd int64,
) error {
	return apiv27.UpdateIsiQuotaHardThresholdByIDWithZone(
		ctx, c.API, id, zone, size, softLimit, advisoryLimit, softGracePrd)
}

// UpdateQuotaThresholdsByIDWithZone modifies only the threshold parameters
// supplied in params for a quota by ID in the given access zone using the v27
// endpoint (CSI ControllerModifyVolume path). It mirrors the ModifyQuotaByID
// contract: params keys are AdvisoryLimit, SoftLimit, and SoftGracePrd, and only
// the supplied keys are sent, so unspecified thresholds are left unchanged (a
// supplied nil/0 clears that threshold). The hard threshold is never modified.
func (c *Client) UpdateQuotaThresholdsByIDWithZone(
	ctx context.Context, id, zone string, params map[string]interface{},
) error {
	return apiv27.UpdateIsiQuotaThresholdsByIDWithZone(ctx, c.API, id, zone, params)
}

// ClearQuotaByIDWithZone removes the quota from a volume by quota id with access
// zone, targeting the OneFS 9.16.0+ (PAPI v27) zone-aware quota endpoint.
//
// NOTE: This method requires OneFS 9.16+ (PAPI v27). Unlike ClearQuotaByID
// (which uses the legacy v1 endpoint), this re-targeted method will fail against
// clusters older than OneFS 9.16. Callers on older OneFS must use ClearQuotaByID.
func (c *Client) ClearQuotaByIDWithZone(ctx context.Context, id, zone string) error {
	return apiv27.DeleteIsiQuotaByIDWithZone(ctx, c.API, id, zone)
}

// IsQuotaLicenseActivated checks if SmartQuotas has been activated (either licensed or in evaluation)
func (c *Client) IsQuotaLicenseActivated(ctx context.Context) (bool, error) {
	return apiV5.IsQuotaLicenseActivated(ctx, c.API)
}
