package vertexaireasoningengine


type VertexAiReasoningEngineSpecDeploymentSpecAgentGatewayConfig struct {
	// agent_to_anywhere_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_reasoning_engine#agent_to_anywhere_config VertexAiReasoningEngine#agent_to_anywhere_config}
	AgentToAnywhereConfig *VertexAiReasoningEngineSpecDeploymentSpecAgentGatewayConfigAgentToAnywhereConfig `field:"optional" json:"agentToAnywhereConfig" yaml:"agentToAnywhereConfig"`
	// client_to_agent_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_reasoning_engine#client_to_agent_config VertexAiReasoningEngine#client_to_agent_config}
	ClientToAgentConfig *VertexAiReasoningEngineSpecDeploymentSpecAgentGatewayConfigClientToAgentConfig `field:"optional" json:"clientToAgentConfig" yaml:"clientToAgentConfig"`
}

