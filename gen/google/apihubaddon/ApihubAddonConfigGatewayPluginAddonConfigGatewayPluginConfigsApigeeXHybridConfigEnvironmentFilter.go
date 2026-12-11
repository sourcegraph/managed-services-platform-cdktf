package apihubaddon


type ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfigEnvironmentFilter struct {
	// Indicates if this filter should match all environments or only a subset of environments.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/apihub_addon#all_environments ApihubAddon#all_environments}
	AllEnvironments interface{} `field:"optional" json:"allEnvironments" yaml:"allEnvironments"`
	// If provided, only environments in this list are matched.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/apihub_addon#environments ApihubAddon#environments}
	Environments *[]*string `field:"optional" json:"environments" yaml:"environments"`
}

