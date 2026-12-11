package dialogflowtool


type DialogflowToolOpenApiSpecAuthenticationBearerTokenConfig struct {
	// Optional.
	//
	// The name of the SecretManager secret version resource storing the Bearer token.
	// If this field is set, the 'token' field will be ignored.
	// Format: 'projects/{project}/secrets/{secret}/versions/{version}'
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_tool#secret_version_for_token DialogflowTool#secret_version_for_token}
	SecretVersionForToken *string `field:"optional" json:"secretVersionForToken" yaml:"secretVersionForToken"`
	// Optional. The text token appended to the text 'Bearer' to the request Authorization header.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_tool#token DialogflowTool#token}
	Token *string `field:"optional" json:"token" yaml:"token"`
}

