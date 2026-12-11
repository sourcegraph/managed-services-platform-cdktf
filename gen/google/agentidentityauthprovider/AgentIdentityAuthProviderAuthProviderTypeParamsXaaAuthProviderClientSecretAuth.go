package agentidentityauthprovider


type AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuth struct {
	// Required. The client identifier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#client_id AgentIdentityAuthProvider#client_id}
	ClientId *string `field:"required" json:"clientId" yaml:"clientId"`
	// Required. Input only. The client secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#client_secret AgentIdentityAuthProvider#client_secret}
	ClientSecret *string `field:"required" json:"clientSecret" yaml:"clientSecret"`
}

