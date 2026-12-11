package cesagent


type CesAgentRemoteA2AAgent struct {
	// a2a_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_agent#a2a_config CesAgent#a2a_config}
	A2AConfig *CesAgentRemoteA2AAgentA2AConfig `field:"required" json:"a2AConfig" yaml:"a2AConfig"`
}

