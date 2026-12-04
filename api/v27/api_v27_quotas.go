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

// quotaPathV27 is the OneFS 9.16.0+ (PAPI v27) quota collection. With the zone
// query parameter, OneFS scopes every quota operation to that access zone,
// giving true per-zone quota isolation that the legacy v1-v26 endpoints do not
// provide (there the zone parameter only scopes user/group resolution).
const quotaPathV27 = "platform/27/quota/quotas"

var (
	errEmptyPath          = errors.New("path cannot be empty")
	errEmptyQuotaIdentity = errors.New("quota id cannot be empty")
)

// thresholdParamKeys maps the public ControllerModifyVolume parameter names to
// their PAPI v27 quota threshold JSON keys, mirroring the v1 ModifyIsiQuotaByID
// contract so the two implementations accept identical inputs.
var thresholdParamKeys = map[string]string{
	"AdvisoryLimit": "advisory",
	"SoftLimit":     "soft",
	"SoftGracePrd":  "soft_grace",
}

// isiThresholdsReqV27 is the request-side thresholds payload for a v27 quota.
// The optional soft/advisory/grace fields use omitempty, so an unset (zero)
// value is omitted from the JSON entirely and OneFS leaves the existing value
// unchanged, matching the behavior of the v1 quota request types. Hard is
// always sent. The JSON tags mirror the v1 wire contract. The v1 equivalent
// (isiThresholdsReq) is unexported, so a v27-local request type is defined
// here; the response types are still reused from api/v1.
type isiThresholdsReqV27 struct {
	Advisory  interface{} `json:"advisory,omitempty"`
	Hard      interface{} `json:"hard"`
	Soft      interface{} `json:"soft,omitempty"`
	SoftGrace interface{} `json:"soft_grace,omitempty"`
}

// isiQuotaReqV27 is the POST body for creating a v27 directory quota. It mirrors
// the v1 IsiQuotaReq wire contract (using the unexported v27 thresholds type), but
// intentionally omits the v1 `thresholds_include_overhead` field: the PAPI v27
// quota spec marks it deprecated ("Use the option 'thresholds_on'"). Omitting it
// lets OneFS apply the documented `thresholds_on` default of `fslogicalsize`,
// which is equivalent to the legacy `thresholds_include_overhead: false`.
type isiQuotaReqV27 struct {
	Enforced         bool                `json:"enforced"`
	IncludeSnapshots bool                `json:"include_snapshots"`
	Path             string              `json:"path"`
	Thresholds       isiThresholdsReqV27 `json:"thresholds"`
	Type             string              `json:"type"`
	Container        bool                `json:"container"`
}

// isiUpdateQuotaReqV27 is the PUT body for a v27 quota hard-threshold (size)
// update. It carries the full threshold set so a size change never silently
// drops the soft/advisory/grace values. Like isiQuotaReqV27 it omits the
// deprecated `thresholds_include_overhead` field per the PAPI v27 quota spec.
type isiUpdateQuotaReqV27 struct {
	Enforced   bool                `json:"enforced"`
	Thresholds isiThresholdsReqV27 `json:"thresholds"`
}

// nilIfZero returns the value, or nil when it is zero, so an unset optional
// threshold is not sent as a literal 0. In an omitempty struct field the nil is
// omitted (OneFS leaves it unchanged); in a plain map it is marshaled as JSON
// null (OneFS clears it).
func nilIfZero(v int64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

// quotaZoneParams returns the zone query parameter for a v27 quota request, or
// nil when zone is empty. An empty zone is a valid input meaning "use the v27
// endpoint with no ?zone= parameter" — the non-zone behavior served by the
// newer API for the per-cluster zoneAwareQuota=false + OneFS >= 9.16 path
// (parent ER AC-006 / FR-2.1). It is NOT an error.
func quotaZoneParams(zone string) api.OrderedValues {
	if zone == "" {
		return nil
	}
	return api.OrderedValues{{[]byte("zone"), []byte(zone)}}
}

// newThresholds builds a thresholds payload, nil-ing any unset (zero) optional
// limit (via nilIfZero) so it is omitted from the JSON and OneFS leaves it
// unchanged instead of setting it to zero. Hard is always sent.
func newThresholds(size, softLimit, advisoryLimit, softGracePrd int64) isiThresholdsReqV27 {
	return isiThresholdsReqV27{
		Hard:      size,
		Soft:      nilIfZero(softLimit),
		Advisory:  nilIfZero(advisoryLimit),
		SoftGrace: nilIfZero(softGracePrd),
	}
}

// CreateIsiQuotaWithZone creates a directory quota on path in the given access
// zone. The hard threshold (size) is always sent; soft, advisory, and
// soft-grace-period are sent only when non-zero. When zone is empty the request
// is sent to the v27 endpoint with no ?zone= parameter (non-zone behavior).
// PowerScale errors are returned unchanged. An empty path is rejected before any
// request is issued.
func CreateIsiQuotaWithZone(
	ctx context.Context,
	client api.Client,
	path, zone string,
	container bool,
	size, softLimit, advisoryLimit, softGracePrd int64,
) (string, error) {
	if path == "" {
		return "", errEmptyPath
	}

	// PAPI call: POST https://1.2.3.4:8080/platform/27/quota/quotas[?zone=<zone>]
	data := &isiQuotaReqV27{
		Enforced:         true,
		IncludeSnapshots: false,
		Path:             path,
		Container:        container,
		Type:             "directory",
		Thresholds:       newThresholds(size, softLimit, advisoryLimit, softGracePrd),
	}

	var quotaResp apiv1.IsiQuota
	if err := client.Post(ctx, quotaPathV27, "", quotaZoneParams(zone), nil, data, &quotaResp); err != nil {
		return "", err
	}
	return quotaResp.ID, nil
}

// GetIsiQuotaWithZone queries the quota for a directory path in the given
// access zone. A quota that belongs to a different zone is reported by
// PowerScale as not found; that error is returned unchanged. When zone is empty
// the query carries only the path (no ?zone=), the non-zone v27 behavior. An
// empty path is rejected before any request is issued.
func GetIsiQuotaWithZone(
	ctx context.Context,
	client api.Client,
	path, zone string,
) (*apiv1.IsiQuota, error) {
	if path == "" {
		return nil, errEmptyPath
	}

	// PAPI call: GET https://1.2.3.4:8080/platform/27/quota/quotas?path=<path>[&zone=<zone>]
	params := api.OrderedValues{{[]byte("path"), []byte(path)}}
	if zone != "" {
		params = append(params, [][]byte{[]byte("zone"), []byte(zone)})
	}
	var quotaResp apiv1.IsiQuotaListResp
	if err := client.Get(ctx, quotaPathV27, "", params, nil, &quotaResp); err != nil {
		return nil, err
	}
	if len(quotaResp.Quotas) > 0 {
		return &quotaResp.Quotas[0], nil
	}
	return nil, fmt.Errorf("quota not found for path %q in zone %q", path, zone)
}

// GetAllIsiQuotaWithZone lists every quota visible in the given access zone,
// following resume tokens until all pages have been read. The zone query
// parameter is sent on the first request only; continuation requests carry just
// the resume token. OneFS rejects a resume token sent together with zone (HTTP
// 400 AEC_BAD_REQUEST, "...zone not permitted with resume"), and the resume
// token already encodes the zone scope, so it must not be repeated. When zone is
// empty the first request omits ?zone= too (non-zone v27 behavior). PowerScale
// errors are returned unchanged.
func GetAllIsiQuotaWithZone(
	ctx context.Context,
	client api.Client,
	zone string,
) ([]*apiv1.IsiQuota, error) {
	// First page: PAPI call: GET https://1.2.3.4:8080/platform/27/quota/quotas[?zone=<zone>]
	var resp *apiv1.IsiQuotaListRespResume
	if err := client.Get(ctx, quotaPathV27, "", quotaZoneParams(zone), nil, &resp); err != nil {
		return nil, err
	}

	var quotas []*apiv1.IsiQuota
	for resp != nil {
		quotas = append(quotas, resp.Quotas...)
		if resp.Resume == "" {
			break
		}

		// Continuation page: PAPI call: GET .../platform/27/quota/quotas?resume=<token>
		// The zone is NOT repeated — OneFS 9.16 (PAPI v27) returns HTTP 400
		// AEC_BAD_REQUEST ("...zone not permitted with resume") if zone is sent
		// alongside a resume token, and the token already encodes the zone scope.
		var next *apiv1.IsiQuotaListRespResume
		resumeQS := api.OrderedValues{{[]byte("resume"), []byte(resp.Resume)}}
		if err := client.Get(ctx, quotaPathV27, "", resumeQS, nil, &next); err != nil {
			return nil, err
		}
		resp = next
	}

	return quotas, nil
}

// GetIsiQuotaByIDWithZone queries an individual quota by ID in the given access
// zone. A quota that belongs to a different zone is reported by PowerScale as
// not found; that error is returned unchanged. When zone is empty the request
// omits ?zone= (non-zone v27 behavior). An empty id is rejected before any
// request is issued.
func GetIsiQuotaByIDWithZone(
	ctx context.Context,
	client api.Client,
	id, zone string,
) (*apiv1.IsiQuota, error) {
	if id == "" {
		return nil, errEmptyQuotaIdentity
	}

	// PAPI call: GET https://1.2.3.4:8080/platform/27/quota/quotas/<id>[?zone=<zone>]
	var quotaResp apiv1.IsiQuotaListResp
	if err := client.Get(ctx, quotaPathV27, url.PathEscape(id), quotaZoneParams(zone), nil, &quotaResp); err != nil {
		return nil, err
	}
	if len(quotaResp.Quotas) > 0 {
		return &quotaResp.Quotas[0], nil
	}
	return nil, fmt.Errorf("quota not found for id %q in zone %q", id, zone)
}

// UpdateIsiQuotaHardThresholdByIDWithZone updates the hard threshold (size) of a
// quota by ID in the given access zone. The full threshold set (hard, soft,
// advisory, soft-grace-period) is sent so a size change never drops the other
// thresholds. Unset (zero) soft/advisory/grace values are omitted so OneFS
// leaves the existing values unchanged; hard is always sent. When zone is empty
// the request omits ?zone= (non-zone v27 behavior). PowerScale errors are
// returned unchanged. An empty id is rejected before any request is issued.
func UpdateIsiQuotaHardThresholdByIDWithZone(
	ctx context.Context,
	client api.Client,
	id, zone string,
	size, softLimit, advisoryLimit, softGracePrd int64,
) error {
	if id == "" {
		return errEmptyQuotaIdentity
	}

	// PAPI call: PUT https://1.2.3.4:8080/platform/27/quota/quotas/<id>[?zone=<zone>]
	data := &isiUpdateQuotaReqV27{
		Enforced:   true,
		Thresholds: newThresholds(size, softLimit, advisoryLimit, softGracePrd),
	}

	var quotaResp apiv1.IsiQuota
	return client.Put(ctx, quotaPathV27, url.PathEscape(id), quotaZoneParams(zone), nil, data, &quotaResp)
}

// UpdateIsiQuotaThresholdsByIDWithZone modifies only the threshold parameters
// supplied in params for a quota by ID in the given access zone, supporting the
// CSI ControllerModifyVolume path. It mirrors the v1 ModifyIsiQuotaByID
// contract: params keys are AdvisoryLimit, SoftLimit, and SoftGracePrd, and ONLY
// the keys present in params are sent, so a threshold the caller did not specify
// is left unchanged. A supplied key whose value is nil or 0 is sent as JSON null
// (OneFS clears it); a non-zero int64 sets it. The hard threshold is never sent,
// so the size is not modified on this path. When zone is empty the request omits
// ?zone= (non-zone v27 behavior). PowerScale errors are returned unchanged. An
// empty id is rejected before any request is issued.
func UpdateIsiQuotaThresholdsByIDWithZone(
	ctx context.Context,
	client api.Client,
	id, zone string,
	params map[string]interface{},
) error {
	if id == "" {
		return errEmptyQuotaIdentity
	}

	// Build the thresholds object with only the specified parameters so that
	// unspecified thresholds are left unchanged (a supplied nil/0 clears).
	thresholds := make(map[string]interface{})
	for key, value := range params {
		jsonKey, ok := thresholdParamKeys[key]
		if !ok {
			return fmt.Errorf("unsupported param key: %s", key)
		}
		switch v := value.(type) {
		case nil:
			thresholds[jsonKey] = nil
		case int64:
			thresholds[jsonKey] = nilIfZero(v)
		default:
			return fmt.Errorf("%s must be int64 or nil, got %T", key, value)
		}
	}

	// PAPI call: PUT https://1.2.3.4:8080/platform/27/quota/quotas/<id>[?zone=<zone>]
	data := map[string]interface{}{"thresholds": thresholds}

	var quotaResp apiv1.IsiQuota
	return client.Put(ctx, quotaPathV27, url.PathEscape(id), quotaZoneParams(zone), nil, data, &quotaResp)
}

// DeleteIsiQuotaByIDWithZone deletes the quota matching id in the given access
// zone against the v27 endpoint. It requires OneFS 9.16+ (PAPI v27) and will
// fail against older clusters; callers on older OneFS must use the legacy v1
// delete. An empty id is rejected because it would address the collection
// endpoint, which bulk-deletes quotas. When zone is empty the request omits
// ?zone= (non-zone v27 behavior). The request is issued directly against v27 and
// is never retried against v1. PowerScale errors are returned unchanged.
func DeleteIsiQuotaByIDWithZone(
	ctx context.Context,
	client api.Client,
	id, zone string,
) error {
	if id == "" {
		return errEmptyQuotaIdentity
	}

	// PAPI call: DELETE https://1.2.3.4:8080/platform/27/quota/quotas/<id>[?zone=<zone>]
	return client.Delete(ctx, quotaPathV27, url.PathEscape(id), quotaZoneParams(zone), nil, nil)
}
