package cestoolset


type CesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfig struct {
	// Client parameter name to pass through. Must be in the format '$context.variables.<name_of_variable>'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_toolset#client_key CesToolset#client_key}
	ClientKey *string `field:"required" json:"clientKey" yaml:"clientKey"`
	// Issuer parameter name to pass through. Must be in the format '$context.variables.<name_of_variable>'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_toolset#issuer CesToolset#issuer}
	Issuer *string `field:"required" json:"issuer" yaml:"issuer"`
	// Subject parameter name to pass through. Must be in the format '$context.variables.<name_of_variable>'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_toolset#subject CesToolset#subject}
	Subject *string `field:"required" json:"subject" yaml:"subject"`
}

