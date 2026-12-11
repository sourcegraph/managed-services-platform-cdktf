package vertexaireasoningengine


type VertexAiReasoningEngineSpecDeploymentSpecAgentGatewayConfigAgentToAnywhereConfig struct {
	// Required. The resource name of the Agent Gateway for outbound traffic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_reasoning_engine#agent_gateway VertexAiReasoningEngine#agent_gateway}
	AgentGateway *string `field:"required" json:"agentGateway" yaml:"agentGateway"`
}

