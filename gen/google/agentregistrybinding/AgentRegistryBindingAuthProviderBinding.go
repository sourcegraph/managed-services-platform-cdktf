package agentregistrybinding


type AgentRegistryBindingAuthProviderBinding struct {
	// The resource name of the target auth provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_registry_binding#auth_provider AgentRegistryBinding#auth_provider}
	AuthProvider *string `field:"required" json:"authProvider" yaml:"authProvider"`
	// The continue URI of the auth provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_registry_binding#continue_uri AgentRegistryBinding#continue_uri}
	ContinueUri *string `field:"optional" json:"continueUri" yaml:"continueUri"`
	// The list of OAuth2 scopes of the auth provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_registry_binding#scopes AgentRegistryBinding#scopes}
	Scopes *[]*string `field:"optional" json:"scopes" yaml:"scopes"`
}

