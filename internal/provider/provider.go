// Package provider implements the Savannaa Cloud Terraform provider.
package provider

import (
	"context"
	"os"
	"runtime"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// SwsProvider satisfies the provider.Provider interface.
type SwsProvider struct {
	version string
}

// SwsProviderModel mirrors the HCL block:
//
//	provider "sws" {
//	  api_url      = "https://savannaa.com"
//	  api_key      = "ctk_..."
//	  project_name = "user-..."
//	  region       = "ng-abuja-1"
//	}
//
// Every field is optional in HCL; missing fields fall back to env vars
// (SWS_API_URL, SWS_API_KEY, SWS_PROJECT_NAME, SWS_REGION). This matches
// how kubectl, gcloud, and the openstack CLI all handle credentials so
// users don't have to commit secrets into .tf files.
type SwsProviderModel struct {
	APIURL      types.String `tfsdk:"api_url"`
	APIKey      types.String `tfsdk:"api_key"`
	ProjectName types.String `tfsdk:"project_name"`
	Region      types.String `tfsdk:"region"`
}

// DefaultAPIURL is where the provider talks to Savannaa when nothing else is set.
const DefaultAPIURL = "https://savannaa.com"

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &SwsProvider{version: version}
	}
}

func (p *SwsProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "sws"
	resp.Version = p.version
}

func (p *SwsProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provider for Savannaa Cloud. Manages compute instances, networks, keypairs, and security groups via the Savannaa API.",
		Attributes: map[string]schema.Attribute{
			"api_url": schema.StringAttribute{
				MarkdownDescription: "Savannaa API base URL. Defaults to env var `SWS_API_URL`, then `https://savannaa.com`. Requests are sent to the versioned API (`/api/v1/…`).",
				Optional:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "API key generated from **Account → API Keys** in the console (starts with `ctk_`). Defaults to env var `SWS_API_KEY`. Marked sensitive so it doesn't leak into Terraform output.",
				Optional:            true,
				Sensitive:           true,
			},
			"project_name": schema.StringAttribute{
				MarkdownDescription: "Project name to operate against. Each account has a default `user-<username>` project. Defaults to env var `SWS_PROJECT_NAME`.",
				Optional:            true,
			},
			"region": schema.StringAttribute{
				MarkdownDescription: "Region: `ng-abuja-1` or `ng-lagos-1`. Defaults to env var `SWS_REGION`, then `ng-abuja-1`.",
				Optional:            true,
			},
		},
	}
}

func (p *SwsProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Always log a startup line so terraform's debug log contains real
	// provider context. Useful when triaging plugin-handshake bug
	// reports (especially Windows-only ones) where the underlying
	// hashicorp/go-plugin output is otherwise the only signal.
	tflog.Info(ctx, "sws provider startup", map[string]any{
		"version":                  p.version,
		"os":                       runtime.GOOS,
		"arch":                     runtime.GOARCH,
		"go_version":               runtime.Version(),
		"sws_api_url_env_set":      os.Getenv("SWS_API_URL") != "",
		"sws_api_key_env_set":      os.Getenv("SWS_API_KEY") != "",
		"sws_region_env_set":       os.Getenv("SWS_REGION") != "",
		"sws_project_name_env_set": os.Getenv("SWS_PROJECT_NAME") != "",
	})

	var data SwsProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// ⚠ The default used to be https://api.savannaa.com/v3 — a host that answers
	// nothing — while every doc said https://savannaa.com. Anybody who did not set
	// SWS_API_URL got a provider that could not connect on the first plan.
	apiURL := firstSet(data.APIURL.ValueString(), os.Getenv("SWS_API_URL"), DefaultAPIURL)
	apiKey := firstSet(data.APIKey.ValueString(), os.Getenv("SWS_API_KEY"))
	project := firstSet(data.ProjectName.ValueString(), os.Getenv("SWS_PROJECT_NAME"))
	region := firstSet(data.Region.ValueString(), os.Getenv("SWS_REGION"), "ng-abuja-1")

	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing API key",
			"Set the `api_key` provider attribute or the SWS_API_KEY env var. Generate one in the console: Account → API Keys.",
		)
		return
	}

	client := NewClient(apiURL, apiKey, project, region)
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *SwsProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewInstanceResource,
		NewKeypairResource,
		NewNetworkResource,
		NewSecurityGroupResource,
		// v0.2 — Tier 1
		NewSubnetResource,
		NewRouterResource,
		NewRouterInterfaceResource,
		NewFloatingIPResource,
		NewSecurityGroupRuleResource,
		NewVolumeResource,
		NewVolumeAttachmentResource,
		NewVolumeSnapshotResource,
		// v0.3 — Tier 2: managed services
		NewLoadBalancerResource,
		NewLBListenerResource,
		NewLBPoolResource,
		NewLBMemberResource,
		NewLBHealthMonitorResource,
		NewDNSZoneResource,
		NewDNSRecordResource,
		NewPrivateDNSZoneResource,
		NewObjectBucketResource,
		NewKubernetesTemplateResource,
		NewKubernetesClusterResource,
		NewManagedDatabaseResource,
		// v0.4 — Tier 3: long-tail services
		NewServerlessContainerResource,
		NewFileStorageResource,
		NewCacheResource,
		NewQueueResource,
		NewKafkaResource,
		NewLoggingResource,
		NewCDNResource,
		NewNotificationResource,
		NewPipelineResource,
		NewRegistryResource,
		NewBackupPolicyResource,
		NewBastionResource,
		NewVPCPeeringResource,
		NewVaultSecretResource,
		NewAlarmResource,
		NewTagResource,
		// CSPM (Security Hub)
		NewCspmSuppressionResource,
		NewCspmControlResource,
	}
}

func (p *SwsProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewImageDataSource,
		NewPlanDataSource,
		// v0.2 — lookups by name
		NewNetworkDataSource,
		NewSecurityGroupDataSource,
		// CSPM (Security Hub)
		NewCspmFindingsDataSource,
		// where you can deploy — so no configuration has to hard-code a region slug
		NewRegionsDataSource,
	}
}

func firstSet(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
