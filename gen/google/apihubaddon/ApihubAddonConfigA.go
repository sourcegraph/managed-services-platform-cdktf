package apihubaddon


type ApihubAddonConfigA struct {
	// all_data_addon_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/apihub_addon#all_data_addon_config ApihubAddon#all_data_addon_config}
	AllDataAddonConfig *ApihubAddonConfigAllDataAddonConfig `field:"optional" json:"allDataAddonConfig" yaml:"allDataAddonConfig"`
	// gateway_plugin_addon_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/apihub_addon#gateway_plugin_addon_config ApihubAddon#gateway_plugin_addon_config}
	GatewayPluginAddonConfig *ApihubAddonConfigGatewayPluginAddonConfig `field:"optional" json:"gatewayPluginAddonConfig" yaml:"gatewayPluginAddonConfig"`
}

