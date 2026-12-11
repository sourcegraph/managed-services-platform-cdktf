package agentregistrybinding


type AgentRegistryBindingTarget struct {
	// The identifier of the target Agent, MCP Server, or Endpoint. Format: * 'urn:agent:{publisher}:{namespace}:{name}' * 'urn:mcp:{publisher}:{namespace}:{name}' * 'urn:endpoint:{publisher}:{namespace}:{name}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/agent_registry_binding#identifier AgentRegistryBinding#identifier}
	Identifier *string `field:"required" json:"identifier" yaml:"identifier"`
}

