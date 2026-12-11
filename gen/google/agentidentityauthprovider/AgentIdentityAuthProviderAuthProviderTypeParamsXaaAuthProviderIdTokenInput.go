package agentidentityauthprovider


type AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInput struct {
	// Optional additional claims to include when fetching an ID-JAG, represented as a JSON-encoded string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#id_jag_additional_claims AgentIdentityAuthProvider#id_jag_additional_claims}
	IdJagAdditionalClaims *string `field:"optional" json:"idJagAdditionalClaims" yaml:"idJagAdditionalClaims"`
	// The resource name of the ID-JAG auth provider. Format: 'projects/{{project}}/locations/{{location}}/authProviders/{{auth_provider}}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#id_jag_auth_provider AgentIdentityAuthProvider#id_jag_auth_provider}
	IdJagAuthProvider *string `field:"optional" json:"idJagAuthProvider" yaml:"idJagAuthProvider"`
}

