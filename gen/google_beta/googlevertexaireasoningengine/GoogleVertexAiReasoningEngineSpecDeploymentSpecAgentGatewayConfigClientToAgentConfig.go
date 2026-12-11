package googlevertexaireasoningengine


type GoogleVertexAiReasoningEngineSpecDeploymentSpecAgentGatewayConfigClientToAgentConfig struct {
	// Required. The resource name of the Agent Gateway to use for inbound traffic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#agent_gateway GoogleVertexAiReasoningEngine#agent_gateway}
	AgentGateway *string `field:"required" json:"agentGateway" yaml:"agentGateway"`
}

