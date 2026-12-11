package agentidentityauthprovider


type AgentIdentityAuthProviderAuthProviderTypeParams struct {
	// api_key block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#api_key AgentIdentityAuthProvider#api_key}
	ApiKey *AgentIdentityAuthProviderAuthProviderTypeParamsApiKey `field:"optional" json:"apiKey" yaml:"apiKey"`
	// connector_reference_auth_provider block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#connector_reference_auth_provider AgentIdentityAuthProvider#connector_reference_auth_provider}
	ConnectorReferenceAuthProvider *AgentIdentityAuthProviderAuthProviderTypeParamsConnectorReferenceAuthProvider `field:"optional" json:"connectorReferenceAuthProvider" yaml:"connectorReferenceAuthProvider"`
	// three_legged_oauth block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#three_legged_oauth AgentIdentityAuthProvider#three_legged_oauth}
	ThreeLeggedOauth *AgentIdentityAuthProviderAuthProviderTypeParamsThreeLeggedOauth `field:"optional" json:"threeLeggedOauth" yaml:"threeLeggedOauth"`
	// two_legged_oauth block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#two_legged_oauth AgentIdentityAuthProvider#two_legged_oauth}
	TwoLeggedOauth *AgentIdentityAuthProviderAuthProviderTypeParamsTwoLeggedOauth `field:"optional" json:"twoLeggedOauth" yaml:"twoLeggedOauth"`
	// xaa_auth_provider block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#xaa_auth_provider AgentIdentityAuthProvider#xaa_auth_provider}
	XaaAuthProvider *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProvider `field:"optional" json:"xaaAuthProvider" yaml:"xaaAuthProvider"`
}

