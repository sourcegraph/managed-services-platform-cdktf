package agentregistrybinding


type AgentRegistryBindingTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/agent_registry_binding#create AgentRegistryBinding#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/agent_registry_binding#delete AgentRegistryBinding#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/agent_registry_binding#update AgentRegistryBinding#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

