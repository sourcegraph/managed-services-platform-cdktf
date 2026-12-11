package googleagentregistryservice


type GoogleAgentRegistryServiceAgentSpec struct {
	// The type of the Agent spec content. Possible values: ["NO_SPEC", "A2A_AGENT_CARD"].
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_agent_registry_service#type GoogleAgentRegistryService#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The content of the Agent spec in the JSON format.
	//
	// This payload is validated against the schema for the specified type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_agent_registry_service#content GoogleAgentRegistryService#content}
	Content *string `field:"optional" json:"content" yaml:"content"`
}

