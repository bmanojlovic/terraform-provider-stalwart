package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/tahacodes/terraform-provider-stalwart/internal/client"
	"github.com/tahacodes/terraform-provider-stalwart/internal/schemahash"
)

var _ provider.Provider = (*stalwartProvider)(nil)

type stalwartProvider struct {
	version string
}

type providerModel struct {
	Endpoint    types.String `tfsdk:"endpoint"`
	Username    types.String `tfsdk:"username"`
	Password    types.String `tfsdk:"password"`
	Token       types.String `tfsdk:"token"`
	Insecure    types.Bool   `tfsdk:"insecure"`
	AutoReload  types.Bool   `tfsdk:"auto_reload"`
	SchemaCheck types.String `tfsdk:"schema_check"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &stalwartProvider{version: version}
	}
}

func (p *stalwartProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "stalwart"
	resp.Version = p.version
}

func (p *stalwartProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages configuration of a Stalwart mail and collaboration server through its JMAP management API.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "Base URL of the Stalwart server, for example `https://mail.example.com`. Falls back to the `STALWART_URL` environment variable.",
				Optional:            true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Username for basic authentication. Falls back to the `STALWART_USER` environment variable.",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Password for basic authentication. Falls back to the `STALWART_PASSWORD` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "Bearer token, mutually exclusive with `username` and `password`. Falls back to the `STALWART_TOKEN` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"insecure": schema.BoolAttribute{
				MarkdownDescription: "Skip TLS certificate verification. Defaults to `false`.",
				Optional:            true,
			},
			"schema_check": schema.StringAttribute{
				MarkdownDescription: "What to do when the server's management schema (`GET /api/schema`) differs from the one this provider build was generated from: `error` (default) stops, `warn` continues with a warning, `off` skips the check. A different schema means a different Stalwart version, whose objects may have fields this build does not know or still sends. Falls back to the `STALWART_SCHEMA_CHECK` environment variable.",
				Optional:            true,
				Validators:          []validator.String{stringvalidator.OneOf("error", "warn", "off")},
			},
			"auto_reload": schema.BoolAttribute{
				MarkdownDescription: "Reload the server configuration after applying changes to settings resources, so changes take effect immediately. Directory-backed resources such as users, domains and roles never need a reload. Defaults to `true`.",
				Optional:            true,
			},
		},
	}
}

func (p *stalwartProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := stringOrEnv(config.Endpoint, "STALWART_URL")
	username := stringOrEnv(config.Username, "STALWART_USER")
	password := stringOrEnv(config.Password, "STALWART_PASSWORD")
	token := stringOrEnv(config.Token, "STALWART_TOKEN")

	if endpoint == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Missing Stalwart endpoint",
			"Set the provider `endpoint` attribute or the STALWART_URL environment variable.",
		)
	}

	if token == "" && (username == "" || password == "") {
		resp.Diagnostics.AddError(
			"Missing Stalwart credentials",
			"Set either `token` (STALWART_TOKEN) or both `username` and `password` (STALWART_USER, STALWART_PASSWORD).",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	autoReload := true
	if !config.AutoReload.IsNull() {
		autoReload = config.AutoReload.ValueBool()
	}

	c, err := client.New(ctx, client.Config{
		Endpoint:   endpoint,
		Username:   username,
		Password:   password,
		Token:      token,
		Insecure:   config.Insecure.ValueBool(),
		AutoReload: autoReload,
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to connect to Stalwart", err.Error())
		return
	}

	mode := stringOrEnv(config.SchemaCheck, "STALWART_SCHEMA_CHECK")
	if mode == "" {
		mode = "error"
	}
	if mode != "off" {
		checkSchema(ctx, c, mode, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	resp.ResourceData = c
	resp.DataSourceData = c
}

// checkSchema compares the server's schema with the one this build was
// generated from and reports a mismatch as an error or a warning.
func checkSchema(ctx context.Context, c *client.Client, mode string, diags *diag.Diagnostics) {
	add := diags.AddError
	if mode == "warn" {
		add = diags.AddWarning
	}

	raw, err := c.Schema(ctx)
	if err != nil {
		add("Unable to verify the Stalwart schema", err.Error()+"\n\nSet schema_check = \"off\" to skip this check.")
		return
	}
	sum, err := schemahash.Sum(raw)
	if err != nil {
		add("Unable to verify the Stalwart schema", err.Error())
		return
	}
	if sum != generatedSchemaSHA256 {
		add("Stalwart schema mismatch", fmt.Sprintf(
			"This provider build was generated from the Stalwart %s schema (sha256 %s), but the server publishes a different one (sha256 %s). "+
				"The server most likely runs another Stalwart version. Use the provider release for that version, "+
				"or set schema_check = \"warn\" to continue knowingly.",
			generatedSchemaVersion, generatedSchemaSHA256[:12], sum[:12]))
	}
}

func (p *stalwartProvider) Resources(_ context.Context) []func() resource.Resource {
	resources := make([]func() resource.Resource, 0, len(generatedResources))
	for _, descriptor := range generatedResources {
		resources = append(resources, newGenericResource(descriptor))
	}

	return resources
}

func (p *stalwartProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	dataSources := make([]func() datasource.DataSource, 0, len(generatedDataSources))
	for _, descriptor := range generatedDataSources {
		dataSources = append(dataSources, newGenericDataSource(descriptor))
	}

	return dataSources
}

func stringOrEnv(v types.String, key string) string {
	if !v.IsNull() && v.ValueString() != "" {
		return v.ValueString()
	}

	return os.Getenv(key)
}
