// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/oliver-binns/appstore-go/bundleids"
	"github.com/oliver-binns/appstore-go/networking"
	"github.com/oliver-binns/appstore-go/openapi"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &BundleIDResource{}
var _ resource.ResourceWithImportState = &BundleIDResource{}
var _ resource.ResourceWithValidateConfig = &BundleIDResource{}

// App Store Connect only accepts letters, digits, spaces and . - ' in bundle ID names.
var bundleIDNamePattern = regexp.MustCompile(`^[\p{L}\p{N} .'-]+$`)

// Bundle ID strings may only contain A-Z, a-z, 0-9, hyphens and periods (see CFBundleIdentifier docs).
// Wildcard App IDs end in "*", for example "com.example.*", or are just "*".
var bundleIDIdentifierPattern = regexp.MustCompile(`^(?:[A-Za-z0-9.-]+\*?|\*)$`)

type bundleIDClient interface {
	GetBundleID(ctx context.Context, id string) (*bundleids.BundleID, error)
	FindBundleIDByIdentifier(ctx context.Context, identifier string) (*bundleids.BundleID, error)
	CreateBundleID(ctx context.Context, bundleID bundleids.BundleID) (*bundleids.BundleID, error)
	ModifyBundleID(ctx context.Context, id string, bundleID bundleids.BundleID) (*bundleids.BundleID, error)
	DeleteBundleID(ctx context.Context, id string) error
}

func NewBundleIDResource() resource.Resource {
	return &BundleIDResource{}
}

// BundleIDResource defines the resource implementation.
type BundleIDResource struct {
	client bundleIDClient
}

// BundleIDResourceModel describes the resource data model.
type BundleIDResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Identifier types.String `tfsdk:"identifier"`
	Platform   types.String `tfsdk:"platform"`
	SeedID     types.String `tfsdk:"seed_id"`
}

func (r *BundleIDResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bundle_id"
}

func (r *BundleIDResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a bundle ID registered in App Store Connect.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique identifier for the bundle ID resource (Apple-assigned, not the identifier string).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the bundle ID. May only contain letters, numbers, spaces and the characters `.`, `-` and `'`, and must not start or end with a space.",
			},
			"identifier": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The bundle ID identifier string (e.g. `com.example.app`). May only contain letters, numbers, `-` and `.`, optionally ending in `*` for a wildcard App ID. Immutable after creation. Bundle IDs are case-insensitive, so changing only the casing does not replace the bundle ID or change the casing registered with Apple.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIf(
						identifierRequiresReplace,
						"Changing the identifier, other than its casing, replaces the bundle ID.",
						"Changing the identifier, other than its casing, replaces the bundle ID.",
					),
				},
			},
			"platform": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The platform of the bundle ID. App Store Connect now stores every new bundle ID as `UNIVERSAL`, so this is always set by the provider rather than configured.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"seed_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The App ID Prefix (seed ID) Apple assigned to the bundle ID. This is normally the team ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Bundle IDs are case-insensitive (see CFBundleIdentifier docs), so a case-only change is the same bundle ID.
func identifierRequiresReplace(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = !strings.EqualFold(req.PlanValue.ValueString(), req.StateValue.ValueString())
}

func (r *BundleIDResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var name, identifier types.String

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("identifier"), &identifier)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !name.IsNull() && !name.IsUnknown() {
		if !bundleIDNamePattern.MatchString(name.ValueString()) {
			resp.Diagnostics.AddAttributeError(
				path.Root("name"),
				"Invalid Bundle ID Name",
				"The name may only contain letters, numbers, spaces and the characters `.`, `-` and `'`.",
			)
		} else if strings.TrimSpace(name.ValueString()) != name.ValueString() {
			// App Store Connect may trim the name, which would make the saved state differ from the plan.
			resp.Diagnostics.AddAttributeError(
				path.Root("name"),
				"Invalid Bundle ID Name",
				"The name must not start or end with a space.",
			)
		}
	}

	if !identifier.IsNull() && !identifier.IsUnknown() && !bundleIDIdentifierPattern.MatchString(identifier.ValueString()) {
		resp.Diagnostics.AddAttributeError(
			path.Root("identifier"),
			"Invalid Bundle ID Identifier",
			"The identifier may only contain letters, numbers and the characters `-` and `.`, optionally ending in `*` for a wildcard App ID.",
		)
	}
}

func (r *BundleIDResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(bundleIDClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected bundleIDClient, got: %T.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *BundleIDResource) populateState(data *BundleIDResourceModel, bundleID *bundleids.BundleID) {
	data.ID = types.StringValue(bundleID.ID)
	data.Name = types.StringValue(bundleID.Name)
	// Keep the configured casing if Apple's differs, or every plan would show a change.
	if !strings.EqualFold(data.Identifier.ValueString(), bundleID.Identifier) {
		data.Identifier = types.StringValue(bundleID.Identifier)
	}
	data.Platform = types.StringValue(string(bundleID.Platform))
	data.SeedID = types.StringValue(bundleID.SeedID)
}

func (r *BundleIDResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data BundleIDResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	bundleID, err := r.client.CreateBundleID(ctx, bundleids.BundleID{
		Name:       data.Name.ValueString(),
		Identifier: data.Identifier.ValueString(),
		// App Store Connect requires a platform but stores every value as UNIVERSAL.
		Platform: openapi.Universal,
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create bundle ID, got error: %s", err))
		return
	}

	tflog.Trace(ctx, "created a new bundle ID")

	// Wait for eventual consistency before the implicit post-apply refresh reads this back.
	created := bundleID
	bundleID, err = waitForResource(ctx, func() (*bundleids.BundleID, error) {
		return r.client.GetBundleID(ctx, created.ID)
	})
	if err != nil {
		// Still save what was created so Terraform tracks it (as tainted) instead of
		// trying to create it again and getting a 409 for the reused identifier.
		r.populateState(&data, created)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Bundle ID was created but did not become visible in time: %s", err))
		return
	}

	r.populateState(&data, bundleID)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BundleIDResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data BundleIDResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	bundleID, err := r.client.GetBundleID(ctx, data.ID.ValueString())
	if errors.Is(err, networking.ErrNotFound) {
		// Deleted outside Terraform: drop it from state so it gets recreated.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read bundle ID, got error: %s", err))
		return
	}

	r.populateState(&data, bundleID)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BundleIDResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data BundleIDResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.ModifyBundleID(ctx, data.ID.ValueString(), bundleids.BundleID{
		Name: data.Name.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to modify bundle ID, got error: %s", err))
		return
	}

	tflog.Trace(ctx, "modified a bundle ID")

	// Only the name can change, so save the plan rather than the PATCH response, which
	// may omit attributes (leaving them blank) and would make state differ from the plan.
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BundleIDResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data BundleIDResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteBundleID(ctx, data.ID.ValueString())
	if errors.Is(err, networking.ErrNotFound) {
		// Already gone (deleted out of band, or a previous destroy timed out while waiting).
		tflog.Trace(ctx, "bundle ID already deleted")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete bundle ID, got error: %s", err))
		return
	}

	tflog.Trace(ctx, "deleted a bundle ID")

	// Wait so an immediate recreate (e.g. forced replace) doesn't 409 on the reused identifier.
	if err := waitForResourceDeleted(ctx, func() (*bundleids.BundleID, error) {
		return r.client.GetBundleID(ctx, data.ID.ValueString())
	}); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Bundle ID was deleted but did not disappear from the API in time: %s", err))
		return
	}
}

func (r *BundleIDResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data BundleIDResourceModel

	bundleID, err := r.client.FindBundleIDByIdentifier(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to import bundle ID, got error: %s", err))
		return
	}
	// FindBundleIDByIdentifier only returns an exact (case-insensitive) identifier match.
	if bundleID == nil {
		resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No bundle ID found with identifier %q", req.ID))
		return
	}

	r.populateState(&data, bundleID)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
