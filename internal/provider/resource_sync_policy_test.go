package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/mock"

	cybrapi "github.com/cyberark/terraform-provider-cyberark/internal/cyberark"
)

func importedSyncPolicyState(t *testing.T, r *syncPolicyResource, id string) tfsdk.State {
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(context.Background()), nil)}
	diags := state.SetAttribute(context.Background(), path.Root("id"), types.StringValue(id))
	if diags.HasError() {
		t.Fatalf("setting the import state: %v", diags)
	}
	return state
}

func policyWithSafeFilter() *cybrapi.PolicyExternalOutput {
	return &cybrapi.PolicyExternalOutput{
		ID:     String("policy-1"),
		Source: &cybrapi.Source{SourceID: "store-source"},
		Target: &cybrapi.Target{TargetID: "store-target"},
		Filter: &cybrapi.FilterResponse{Type: String("PAM_SAFE"), Data: &cybrapi.SafeDataFilter{SafeName: String("safe_1")}},
	}
}

func policyWithoutFilter() *cybrapi.PolicyExternalOutput {
	policy := policyWithSafeFilter()
	policy.Filter = nil
	return policy
}

func readImportedSyncPolicy(t *testing.T, shAPI *cybrapi.MockSecretsHubAPI) *resource.ReadResponse {
	r := &syncPolicyResource{api: &cybrapi.API{SecretsHubAPI: shAPI}}
	state := importedSyncPolicyState(t, r, "policy-1")
	resp := &resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, resp)
	return resp
}

func assertSafeFilterInState(t *testing.T, resp *resource.ReadResponse) {
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %v", resp.Diagnostics)
	}
	var got syncPolicyModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &got)...)
	if got.SafeName.ValueString() != "safe_1" || got.Type.ValueString() != "PAM_SAFE" {
		t.Errorf("expected safe_name=safe_1 and safe_type=PAM_SAFE, got %q and %q", got.SafeName.ValueString(), got.Type.ValueString())
	}
}

func TestSyncPolicyResource_Read_SafeFilterInPolicyResponse(t *testing.T) {
	shAPI := cybrapi.NewMockSecretsHubAPI()
	shAPI.On("GetSyncPolicy", mock.Anything, "policy-1").Return(policyWithSafeFilter(), nil)

	resp := readImportedSyncPolicy(t, shAPI)

	assertSafeFilterInState(t, resp)
}

func TestSyncPolicyResource_Read_NoFilter_ReturnsFilterNotReadyError(t *testing.T) {
	shAPI := cybrapi.NewMockSecretsHubAPI()
	shAPI.On("GetSyncPolicy", mock.Anything, "policy-1").Return(policyWithoutFilter(), nil)

	resp := readImportedSyncPolicy(t, shAPI)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected an error diagnostic, got none")
	}
	err := resp.Diagnostics.Errors()[0]
	if err.Summary() != "Sync policy filter not ready" {
		t.Errorf("unexpected error summary %q", err.Summary())
	}
	if !strings.Contains(err.Detail(), "policy-1") {
		t.Errorf("expected the policy ID in the error detail, got %q", err.Detail())
	}
}

// Raw Secrets Hub response for a sync policy: the filter has no id, only type and data.
const syncPolicyAPIResponse = `{
  "id": "policy-6ef037fd-19ed-4666-a19f-7c3ba087d30e",
  "name": "test_sync_policy_test",
  "source": {"id": "store-1dfbf05d-9944-4b27-8748-e9ba22f2dae5"},
  "target": {"id": "store-e77c7024-ad45-488b-aa44-37f2db2152b1"},
  "filter": {"type": "PAM_SAFE", "data": {"safeName": "test_safe_migration"}},
  "transformation": {"id": "trns-password-only-plaintext-aws-pam-pcloud"},
  "state": {"current": "ENABLED"}
}`

func TestSyncPolicyResource_Read_RealAPIResponse_MapsEveryAttribute(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		requests = append(requests, req.URL.Path)
		rw.Write([]byte(syncPolicyAPIResponse))
	}))
	defer server.Close()

	r := &syncPolicyResource{api: &cybrapi.API{SecretsHubAPI: cybrapi.NewSecretsHubAPI(server.URL, []byte("token"))}}
	state := importedSyncPolicyState(t, r, "policy-6ef037fd-19ed-4666-a19f-7c3ba087d30e")
	resp := &resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %v", resp.Diagnostics)
	}
	var got syncPolicyModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &got)...)
	want := map[string]string{
		"id":        "policy-6ef037fd-19ed-4666-a19f-7c3ba087d30e",
		"name":      "test_sync_policy_test",
		"source_id": "store-1dfbf05d-9944-4b27-8748-e9ba22f2dae5",
		"target_id": "store-e77c7024-ad45-488b-aa44-37f2db2152b1",
		"type":      "PAM_SAFE",
		"safe_name": "test_safe_migration",
	}
	have := map[string]string{
		"id":        got.ID.ValueString(),
		"name":      got.Name.ValueString(),
		"source_id": got.SourceID.ValueString(),
		"target_id": got.TargetID.ValueString(),
		"type":      got.Type.ValueString(),
		"safe_name": got.SafeName.ValueString(),
	}
	for k, v := range want {
		if have[k] != v {
			t.Errorf("%s: expected %q, got %q", k, v, have[k])
		}
	}
	if len(requests) != 1 || !strings.HasPrefix(requests[0], "/api/policies/") {
		t.Errorf("expected a single GET to /api/policies/<id>, got %v", requests)
	}
}
