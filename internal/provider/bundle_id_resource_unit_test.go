// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/oliver-binns/appstore-go/bundleids"
	"github.com/oliver-binns/appstore-go/networking"
	"github.com/oliver-binns/appstore-go/openapi"
)

type mockBundleIDClient struct {
	getBundleIDFn              func(ctx context.Context, id string) (*bundleids.BundleID, error)
	findBundleIDByIdentifierFn func(ctx context.Context, identifier string) (*bundleids.BundleID, error)
	createBundleIDFn           func(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error)
	modifyBundleIDFn           func(ctx context.Context, id string, bundleID bundleids.BundleID) (*bundleids.BundleID, error)
	deleteBundleIDFn           func(ctx context.Context, id string) error
}

func (m *mockBundleIDClient) GetBundleID(ctx context.Context, id string) (*bundleids.BundleID, error) {
	if m.getBundleIDFn != nil {
		return m.getBundleIDFn(ctx, id)
	}
	return &bundleids.BundleID{}, nil
}

func (m *mockBundleIDClient) FindBundleIDByIdentifier(ctx context.Context, identifier string) (*bundleids.BundleID, error) {
	if m.findBundleIDByIdentifierFn != nil {
		return m.findBundleIDByIdentifierFn(ctx, identifier)
	}
	return nil, nil
}

func (m *mockBundleIDClient) CreateBundleID(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
	if m.createBundleIDFn != nil {
		return m.createBundleIDFn(ctx, bundleID)
	}
	return &bundleids.BundleID{}, nil
}

func (m *mockBundleIDClient) ModifyBundleID(ctx context.Context, id string, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
	if m.modifyBundleIDFn != nil {
		return m.modifyBundleIDFn(ctx, id, bundleID)
	}
	return &bundleids.BundleID{}, nil
}

func (m *mockBundleIDClient) DeleteBundleID(ctx context.Context, id string) error {
	if m.deleteBundleIDFn != nil {
		return m.deleteBundleIDFn(ctx, id)
	}
	return nil
}

func bundleIDResourceSchema() schema.Schema {
	r := &BundleIDResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	return schemaResp.Schema
}

func bundleIDPlanVal(s schema.Schema) tftypes.Value {
	return tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, ""),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"seed_id":    tftypes.NewValue(tftypes.String, nil),
	})
}

func TestBundleIDResource_Create_SetsStateCorrectly(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			createBundleIDFn: func(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
				return &bundleids.BundleID{
					ID:         "bundle-uuid",
					Name:       "My App",
					Identifier: "com.example.myapp",
					Platform:   openapi.Universal,
					SeedID:     "ABCDE12345",
				}, nil
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				return &bundleids.BundleID{
					ID:         "bundle-uuid",
					Name:       "My App",
					Identifier: "com.example.myapp",
					Platform:   openapi.Universal,
					SeedID:     "ABCDE12345",
				}, nil
			},
		},
	}

	s := bundleIDResourceSchema()
	planVal := bundleIDPlanVal(s)

	req := resource.CreateRequest{
		Plan: tfsdk.Plan{Schema: s, Raw: planVal},
	}
	resp := &resource.CreateResponse{
		State: tfsdk.State{Schema: s, Raw: planVal},
	}

	r.Create(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}

	var data BundleIDResourceModel
	resp.State.Get(context.Background(), &data)

	if data.ID.ValueString() != "bundle-uuid" {
		t.Errorf("expected ID 'bundle-uuid', got %q", data.ID.ValueString())
	}
	if data.Name.ValueString() != "My App" {
		t.Errorf("expected Name 'My App', got %q", data.Name.ValueString())
	}
	if data.Identifier.ValueString() != "com.example.myapp" {
		t.Errorf("expected Identifier 'com.example.myapp', got %q", data.Identifier.ValueString())
	}
	if data.Platform.ValueString() != "UNIVERSAL" {
		t.Errorf("expected Platform 'UNIVERSAL', got %q", data.Platform.ValueString())
	}
	if data.SeedID.ValueString() != "ABCDE12345" {
		t.Errorf("expected SeedID 'ABCDE12345', got %q", data.SeedID.ValueString())
	}
}

func TestBundleIDResource_Create_ReportsClientError(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			createBundleIDFn: func(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
				return nil, errors.New("api error")
			},
		},
	}

	s := bundleIDResourceSchema()
	planVal := bundleIDPlanVal(s)

	req := resource.CreateRequest{
		Plan: tfsdk.Plan{Schema: s, Raw: planVal},
	}
	resp := &resource.CreateResponse{
		State: tfsdk.State{Schema: s, Raw: planVal},
	}

	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostics, got none")
	}
}

func TestBundleIDResource_Create_WaitsUntilBundleIDVisibleBeforeReturning(t *testing.T) {
	var getBundleIDCalls int

	r := &BundleIDResource{
		client: &mockBundleIDClient{
			createBundleIDFn: func(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
				return &bundleids.BundleID{ID: "bundle-uuid"}, nil
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				getBundleIDCalls++
				if getBundleIDCalls < 3 {
					return nil, networking.ErrNotFound
				}
				return &bundleids.BundleID{ID: id}, nil
			},
		},
	}

	originalTimeout := apiLookupRetryTimeout
	originalPollInterval := apiLookupRetryPollInterval
	defer func() {
		apiLookupRetryTimeout = originalTimeout
		apiLookupRetryPollInterval = originalPollInterval
	}()
	apiLookupRetryTimeout = time.Second
	apiLookupRetryPollInterval = 10 * time.Millisecond

	s := bundleIDResourceSchema()
	planVal := bundleIDPlanVal(s)

	req := resource.CreateRequest{
		Plan: tfsdk.Plan{Schema: s, Raw: planVal},
	}
	resp := &resource.CreateResponse{
		State: tfsdk.State{Schema: s, Raw: planVal},
	}

	r.Create(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}
	if getBundleIDCalls < 3 {
		t.Fatalf("expected Create to poll GetBundleID until visible, got %d call(s)", getBundleIDCalls)
	}
}

func TestBundleIDResource_Create_WarnsAndKeepsStateWhenVisibilityCheckFails(t *testing.T) {
	for name, getErr := range map[string]error{
		"never visible":   networking.ErrNotFound,
		"temporary error": errors.New("unexpected status code: 500"),
	} {
		t.Run(name, func(t *testing.T) {
			shortenRetry(t, 20*time.Millisecond)

			r := &BundleIDResource{
				client: &mockBundleIDClient{
					createBundleIDFn: func(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
						bundleID.ID = "bundle-uuid"
						return &bundleID, nil
					},
					getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
						return nil, getErr
					},
				},
			}

			s := bundleIDResourceSchema()
			planVal := bundleIDPlanVal(s)
			resp := &resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: planVal}}

			r.Create(context.Background(), resource.CreateRequest{
				Plan: tfsdk.Plan{Schema: s, Raw: planVal},
			}, resp)

			// An error would taint the bundle ID, so the next apply would delete and recreate it.
			if resp.Diagnostics.HasError() {
				t.Fatalf("expected no error, got: %v", resp.Diagnostics)
			}
			if resp.Diagnostics.WarningsCount() != 1 {
				t.Fatalf("expected one warning, got: %v", resp.Diagnostics)
			}

			var state BundleIDResourceModel
			resp.Diagnostics.Append(resp.State.Get(context.Background(), &state)...)
			if got := state.ID.ValueString(); got != "bundle-uuid" {
				t.Fatalf("expected state id %q, got %q", "bundle-uuid", got)
			}
			if got := state.Name.ValueString(); got != "My App" {
				t.Fatalf("expected state name %q, got %q", "My App", got)
			}
		})
	}
}

func TestBundleIDResource_Read_SetsStateCorrectly(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				return &bundleids.BundleID{
					ID:         id,
					Name:       "My App",
					Identifier: "com.example.myapp",
					Platform:   openapi.Universal,
					SeedID:     "ABCDE12345",
				}, nil
			},
		},
	}

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.ReadRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}
	resp := &resource.ReadResponse{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}

	r.Read(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}

	var data BundleIDResourceModel
	resp.State.Get(context.Background(), &data)

	if data.ID.ValueString() != "bundle-uuid" {
		t.Errorf("expected ID 'bundle-uuid', got %q", data.ID.ValueString())
	}
	if data.Identifier.ValueString() != "com.example.myapp" {
		t.Errorf("expected Identifier 'com.example.myapp', got %q", data.Identifier.ValueString())
	}
}

func TestBundleIDResource_Update_SetsNameCorrectly(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			modifyBundleIDFn: func(ctx context.Context, id string, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
				return &bundleids.BundleID{
					ID:         id,
					Name:       bundleID.Name,
					Identifier: "com.example.myapp",
					Platform:   openapi.Universal,
					SeedID:     "ABCDE12345",
				}, nil
			},
		},
	}

	s := bundleIDResourceSchema()
	planVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App (renamed)"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: s, Raw: planVal},
		State: tfsdk.State{Schema: s, Raw: planVal},
	}
	resp := &resource.UpdateResponse{
		State: tfsdk.State{Schema: s, Raw: planVal},
	}

	r.Update(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}

	var data BundleIDResourceModel
	resp.State.Get(context.Background(), &data)

	if data.Name.ValueString() != "My App (renamed)" {
		t.Errorf("expected updated Name 'My App (renamed)', got %q", data.Name.ValueString())
	}
}

func TestBundleIDResource_Update_KeepsPlanWhenResponseOmitsAttributes(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			modifyBundleIDFn: func(ctx context.Context, id string, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
				// A response with no attributes decodes to blank fields.
				return &bundleids.BundleID{ID: id}, nil
			},
		},
	}

	s := bundleIDResourceSchema()
	planVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App renamed"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: s, Raw: planVal},
		State: tfsdk.State{Schema: s, Raw: planVal},
	}
	resp := &resource.UpdateResponse{
		State: tfsdk.State{Schema: s, Raw: planVal},
	}

	r.Update(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}

	var data BundleIDResourceModel
	resp.State.Get(context.Background(), &data)

	if data.Name.ValueString() != "My App renamed" {
		t.Errorf("expected Name 'My App renamed', got %q", data.Name.ValueString())
	}
	if data.Identifier.ValueString() != "com.example.myapp" {
		t.Errorf("expected Identifier 'com.example.myapp', got %q", data.Identifier.ValueString())
	}
	if data.Platform.ValueString() != "UNIVERSAL" {
		t.Errorf("expected Platform 'UNIVERSAL', got %q", data.Platform.ValueString())
	}
	if data.SeedID.ValueString() != "ABCDE12345" {
		t.Errorf("expected SeedID 'ABCDE12345', got %q", data.SeedID.ValueString())
	}
}

func TestBundleIDResource_Delete_CallsDeleteOnClient(t *testing.T) {
	var capturedID string

	r := &BundleIDResource{
		client: &mockBundleIDClient{
			deleteBundleIDFn: func(ctx context.Context, id string) error {
				capturedID = id
				return nil
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				return nil, networking.ErrNotFound
			},
		},
	}

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.DeleteRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}
	resp := &resource.DeleteResponse{}

	r.Delete(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}
	if capturedID != "bundle-uuid" {
		t.Errorf("expected DeleteBundleID called with ID 'bundle-uuid', got %q", capturedID)
	}
}

func TestBundleIDResource_Delete_ReportsClientError(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			deleteBundleIDFn: func(ctx context.Context, id string) error {
				return errors.New("api error")
			},
		},
	}

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.DeleteRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}
	resp := &resource.DeleteResponse{}

	r.Delete(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostics, got none")
	}
}

func TestBundleIDResource_Delete_WaitsUntilBundleIDDisappearsAfterSuccessfulDelete(t *testing.T) {
	var deleteCalled bool
	var getBundleIDCalls int

	r := &BundleIDResource{
		client: &mockBundleIDClient{
			deleteBundleIDFn: func(ctx context.Context, id string) error {
				deleteCalled = true
				return nil
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				getBundleIDCalls++
				if getBundleIDCalls < 3 {
					return &bundleids.BundleID{ID: id}, nil
				}
				return nil, networking.ErrNotFound
			},
		},
	}

	originalTimeout := apiLookupRetryTimeout
	originalPollInterval := apiLookupRetryPollInterval
	defer func() {
		apiLookupRetryTimeout = originalTimeout
		apiLookupRetryPollInterval = originalPollInterval
	}()
	apiLookupRetryTimeout = time.Second
	apiLookupRetryPollInterval = 10 * time.Millisecond

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.DeleteRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}
	resp := &resource.DeleteResponse{}

	r.Delete(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}
	if !deleteCalled {
		t.Fatal("expected DeleteBundleID to be called")
	}
	if getBundleIDCalls < 3 {
		t.Fatalf("expected Delete to poll GetBundleID until not found, got %d call(s)", getBundleIDCalls)
	}
}

func TestBundleIDResource_Delete_ErrorsWhenBundleIDNeverDisappears(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			deleteBundleIDFn: func(ctx context.Context, id string) error {
				return nil
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				return &bundleids.BundleID{ID: id}, nil
			},
		},
	}

	originalTimeout := apiLookupRetryTimeout
	originalPollInterval := apiLookupRetryPollInterval
	defer func() {
		apiLookupRetryTimeout = originalTimeout
		apiLookupRetryPollInterval = originalPollInterval
	}()
	apiLookupRetryTimeout = 20 * time.Millisecond
	apiLookupRetryPollInterval = 5 * time.Millisecond

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.DeleteRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}
	resp := &resource.DeleteResponse{}

	r.Delete(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostic, got none")
	}
}

func TestBundleIDResource_Delete_DoesNotWait_WhenDeleteBundleIDFails(t *testing.T) {
	var getBundleIDCalled bool

	r := &BundleIDResource{
		client: &mockBundleIDClient{
			deleteBundleIDFn: func(ctx context.Context, id string) error {
				return errors.New("API unavailable")
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				getBundleIDCalled = true
				return nil, networking.ErrNotFound
			},
		},
	}

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.DeleteRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}
	resp := &resource.DeleteResponse{}

	r.Delete(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostic, got none")
	}
	if getBundleIDCalled {
		t.Fatal("expected Delete NOT to poll GetBundleID when DeleteBundleID fails")
	}
}

func TestBundleIDResource_Delete_SucceedsWhenAlreadyDeleted(t *testing.T) {
	var getBundleIDCalled bool

	r := &BundleIDResource{
		client: &mockBundleIDClient{
			deleteBundleIDFn: func(ctx context.Context, id string) error {
				return fmt.Errorf("%w: no bundle ID exists for id %q", networking.ErrNotFound, id)
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				getBundleIDCalled = true
				return nil, networking.ErrNotFound
			},
		},
	}

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	req := resource.DeleteRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}
	resp := &resource.DeleteResponse{}

	r.Delete(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("expected no error diagnostics, got: %v", resp.Diagnostics)
	}
	if getBundleIDCalled {
		t.Fatal("expected Delete NOT to poll GetBundleID when the bundle ID is already gone")
	}
}

func TestBundleIDResource_ImportState_ByIdentifier(t *testing.T) {
	const testIdentifier = "com.example.myapp"

	r := &BundleIDResource{
		client: &mockBundleIDClient{
			findBundleIDByIdentifierFn: func(ctx context.Context, identifier string) (*bundleids.BundleID, error) {
				if identifier != testIdentifier {
					t.Errorf("expected identifier %q, got %q", testIdentifier, identifier)
				}
				return &bundleids.BundleID{
					ID:         "bundle-uuid",
					Name:       "My App",
					Identifier: identifier,
					Platform:   openapi.Universal,
					SeedID:     "ABCDE12345",
				}, nil
			},
		},
	}

	s := bundleIDResourceSchema()
	emptyVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, ""),
		"name":       tftypes.NewValue(tftypes.String, nil),
		"identifier": tftypes.NewValue(tftypes.String, nil),
		"platform":   tftypes.NewValue(tftypes.String, nil),
		"seed_id":    tftypes.NewValue(tftypes.String, nil),
	})

	req := resource.ImportStateRequest{ID: testIdentifier}
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: s, Raw: emptyVal},
	}

	r.ImportState(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}

	var data BundleIDResourceModel
	resp.State.Get(context.Background(), &data)

	if data.ID.ValueString() != "bundle-uuid" {
		t.Errorf("expected ID 'bundle-uuid', got %q", data.ID.ValueString())
	}
	if data.Identifier.ValueString() != testIdentifier {
		t.Errorf("expected Identifier %q, got %q", testIdentifier, data.Identifier.ValueString())
	}
	if data.SeedID.ValueString() != "ABCDE12345" {
		t.Errorf("expected SeedID 'ABCDE12345', got %q", data.SeedID.ValueString())
	}
}

func TestBundleIDResource_ImportState_NotFound(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			findBundleIDByIdentifierFn: func(ctx context.Context, identifier string) (*bundleids.BundleID, error) {
				return nil, nil
			},
		},
	}

	s := bundleIDResourceSchema()
	emptyVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, ""),
		"name":       tftypes.NewValue(tftypes.String, nil),
		"identifier": tftypes.NewValue(tftypes.String, nil),
		"platform":   tftypes.NewValue(tftypes.String, nil),
		"seed_id":    tftypes.NewValue(tftypes.String, nil),
	})

	req := resource.ImportStateRequest{ID: "com.does.not.exist"}
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: s, Raw: emptyVal},
	}

	r.ImportState(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostics for not-found bundle ID, got none")
	}
}

func TestBundleIDResource_ValidateConfig_Name(t *testing.T) {
	tests := map[string]struct {
		name    tftypes.Value
		wantErr bool
	}{
		"letters digits and spaces": {tftypes.NewValue(tftypes.String, "My App 2"), false},
		"allowed punctuation":       {tftypes.NewValue(tftypes.String, "Oliver's App-v1.0"), false},
		"parentheses":               {tftypes.NewValue(tftypes.String, "My App (renamed)"), true},
		"underscore":                {tftypes.NewValue(tftypes.String, "My_App"), true},
		"leading space":             {tftypes.NewValue(tftypes.String, " My App"), true},
		"trailing space":            {tftypes.NewValue(tftypes.String, "My App "), true},
		"only spaces":               {tftypes.NewValue(tftypes.String, "   "), true},
		"unknown":                   {tftypes.NewValue(tftypes.String, tftypes.UnknownValue), false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s := bundleIDResourceSchema()
			raw := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
				"id":         tftypes.NewValue(tftypes.String, nil),
				"name":       tc.name,
				"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
				"platform":   tftypes.NewValue(tftypes.String, nil),
				"seed_id":    tftypes.NewValue(tftypes.String, nil),
			})

			resp := &resource.ValidateConfigResponse{}
			(&BundleIDResource{}).ValidateConfig(context.Background(), resource.ValidateConfigRequest{
				Config: tfsdk.Config{Schema: s, Raw: raw},
			}, resp)

			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("wantErr=%v, diagnostics: %v", tc.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestBundleIDResource_ValidateConfig_Identifier(t *testing.T) {
	tests := map[string]struct {
		identifier tftypes.Value
		wantErr    bool
	}{
		"reverse dns":         {tftypes.NewValue(tftypes.String, "com.example.myapp"), false},
		"hyphens and digits":  {tftypes.NewValue(tftypes.String, "com.example-2.My-App"), false},
		"wildcard suffix":     {tftypes.NewValue(tftypes.String, "com.example.*"), false},
		"wildcard only":       {tftypes.NewValue(tftypes.String, "*"), false},
		"underscore":          {tftypes.NewValue(tftypes.String, "com.example.my_app"), true},
		"space":               {tftypes.NewValue(tftypes.String, "com.example.my app"), true},
		"non-ascii letter":    {tftypes.NewValue(tftypes.String, "com.exämple.app"), true},
		"asterisk not at end": {tftypes.NewValue(tftypes.String, "com.*.app"), true},
		"empty":               {tftypes.NewValue(tftypes.String, ""), true},
		"unknown":             {tftypes.NewValue(tftypes.String, tftypes.UnknownValue), false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s := bundleIDResourceSchema()
			raw := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
				"id":         tftypes.NewValue(tftypes.String, nil),
				"name":       tftypes.NewValue(tftypes.String, "My App"),
				"identifier": tc.identifier,
				"platform":   tftypes.NewValue(tftypes.String, nil),
				"seed_id":    tftypes.NewValue(tftypes.String, nil),
			})

			resp := &resource.ValidateConfigResponse{}
			(&BundleIDResource{}).ValidateConfig(context.Background(), resource.ValidateConfigRequest{
				Config: tfsdk.Config{Schema: s, Raw: raw},
			}, resp)

			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("wantErr=%v, diagnostics: %v", tc.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestBundleIDResource_Create_AlwaysSendsUniversalPlatform(t *testing.T) {
	var capturedBundleID bundleids.BundleID

	r := &BundleIDResource{
		client: &mockBundleIDClient{
			createBundleIDFn: func(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error) {
				capturedBundleID = bundleID
				return &bundleids.BundleID{ID: "bundle-uuid", Platform: openapi.Universal}, nil
			},
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				return &bundleids.BundleID{ID: "bundle-uuid", Platform: openapi.Universal}, nil
			},
		},
	}

	s := bundleIDResourceSchema()
	planVal := bundleIDPlanVal(s)

	r.Create(context.Background(), resource.CreateRequest{
		Plan: tfsdk.Plan{Schema: s, Raw: planVal},
	}, &resource.CreateResponse{
		State: tfsdk.State{Schema: s, Raw: planVal},
	})

	if capturedBundleID.Platform != openapi.Universal {
		t.Errorf("expected platform %q passed to client, got %q", openapi.Universal, capturedBundleID.Platform)
	}
}

func TestBundleIDResource_Schema_PlatformIsComputedOnly(t *testing.T) {
	attr := bundleIDResourceSchema().Attributes["platform"]
	if !attr.IsComputed() || attr.IsOptional() || attr.IsRequired() {
		t.Fatalf("expected platform to be computed-only, got computed=%v optional=%v required=%v",
			attr.IsComputed(), attr.IsOptional(), attr.IsRequired())
	}
}

func TestBundleIDResource_Read_RemovesResourceWhenNotFound(t *testing.T) {
	r := &BundleIDResource{
		client: &mockBundleIDClient{
			getBundleIDFn: func(ctx context.Context, id string) (*bundleids.BundleID, error) {
				return nil, fmt.Errorf("%w: no bundle ID exists for id %q", networking.ErrNotFound, id)
			},
		},
	}

	s := bundleIDResourceSchema()
	stateVal := tftypes.NewValue(s.Type().TerraformType(context.Background()), map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, "bundle-uuid"),
		"name":       tftypes.NewValue(tftypes.String, "My App"),
		"identifier": tftypes.NewValue(tftypes.String, "com.example.myapp"),
		"platform":   tftypes.NewValue(tftypes.String, "UNIVERSAL"),
		"seed_id":    tftypes.NewValue(tftypes.String, "ABCDE12345"),
	})

	resp := &resource.ReadResponse{State: tfsdk.State{Schema: s, Raw: stateVal}}
	r.Read(context.Background(), resource.ReadRequest{
		State: tfsdk.State{Schema: s, Raw: stateVal},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("expected no error, got: %s", resp.Diagnostics.Errors()[0].Detail())
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected resource to be removed from state")
	}
}

func TestBundleIDResource_Identifier_RequiresReplaceIgnoresCase(t *testing.T) {
	tests := map[string]struct {
		planned types.String
		want    bool
	}{
		"same":            {types.StringValue("com.Example.MyApp"), false},
		"only the casing": {types.StringValue("com.example.myapp"), false},
		"different":       {types.StringValue("com.example.other"), true},
		"unknown":         {types.StringUnknown(), true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s := bundleIDResourceSchema()
			raw := bundleIDPlanVal(s) // only needs to be non-null, so this counts as an update
			req := planmodifier.StringRequest{
				Plan:       tfsdk.Plan{Schema: s, Raw: raw},
				State:      tfsdk.State{Schema: s, Raw: raw},
				PlanValue:  tc.planned,
				StateValue: types.StringValue("com.Example.MyApp"),
			}
			resp := &planmodifier.StringResponse{PlanValue: tc.planned}

			identifier, ok := s.Attributes["identifier"].(schema.StringAttribute)
			if !ok {
				t.Fatal("expected identifier to be a string attribute")
			}
			for _, modifier := range identifier.PlanModifiers {
				modifier.PlanModifyString(context.Background(), req, resp)
			}

			if resp.RequiresReplace != tc.want {
				t.Fatalf("expected RequiresReplace=%v, got %v", tc.want, resp.RequiresReplace)
			}
		})
	}
}

func TestBundleIDResource_PopulateState_Identifier(t *testing.T) {
	tests := map[string]struct {
		current types.String
		want    string
	}{
		"keeps configured casing":         {types.StringValue("com.example.myapp"), "com.example.myapp"},
		"uses Apple's casing on import":   {types.StringNull(), "com.Example.MyApp"},
		"picks up a different identifier": {types.StringValue("com.example.other"), "com.Example.MyApp"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			data := BundleIDResourceModel{Identifier: tc.current}
			(&BundleIDResource{}).populateState(&data, &bundleids.BundleID{Identifier: "com.Example.MyApp"})

			if got := data.Identifier.ValueString(); got != tc.want {
				t.Fatalf("expected identifier %q, got %q", tc.want, got)
			}
		})
	}
}
