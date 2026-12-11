package agentidentityauthprovider


type AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProvider struct {
	// Optional. Additional parameters to be passed to the token endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#additional_parameters AgentIdentityAuthProvider#additional_parameters}
	AdditionalParameters *map[string]*string `field:"optional" json:"additionalParameters" yaml:"additionalParameters"`
	// client_assertion_jwt_auth block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#client_assertion_jwt_auth AgentIdentityAuthProvider#client_assertion_jwt_auth}
	ClientAssertionJwtAuth *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuth `field:"optional" json:"clientAssertionJwtAuth" yaml:"clientAssertionJwtAuth"`
	// client_secret_auth block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#client_secret_auth AgentIdentityAuthProvider#client_secret_auth}
	ClientSecretAuth *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuth `field:"optional" json:"clientSecretAuth" yaml:"clientSecretAuth"`
	// custom_issuer block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#custom_issuer AgentIdentityAuthProvider#custom_issuer}
	CustomIssuer *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuer `field:"optional" json:"customIssuer" yaml:"customIssuer"`
	// id_token_input block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#id_token_input AgentIdentityAuthProvider#id_token_input}
	IdTokenInput *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInput `field:"optional" json:"idTokenInput" yaml:"idTokenInput"`
}

