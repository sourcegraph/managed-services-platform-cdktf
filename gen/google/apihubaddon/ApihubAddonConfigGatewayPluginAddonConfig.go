package apihubaddon


type ApihubAddonConfigGatewayPluginAddonConfig struct {
	// gateway_plugin_configs block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/apihub_addon#gateway_plugin_configs ApihubAddon#gateway_plugin_configs}
	GatewayPluginConfigs interface{} `field:"required" json:"gatewayPluginConfigs" yaml:"gatewayPluginConfigs"`
}

