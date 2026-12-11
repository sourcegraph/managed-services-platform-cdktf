package vertexaisemanticgovernancepolicy


type VertexAiSemanticGovernancePolicyMcpTools struct {
	// The resource name of the McpServer in Agent Registry that is affected by this policy. Format: 'projects/{project}/locations/{location}/mcpServers/{mcpServer}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_semantic_governance_policy#mcp_server VertexAiSemanticGovernancePolicy#mcp_server}
	McpServer *string `field:"required" json:"mcpServer" yaml:"mcpServer"`
	// The resource names of the McpTools used by the Agent that is affected by this policy.
	//
	// At least one tool must be listed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_semantic_governance_policy#tools VertexAiSemanticGovernancePolicy#tools}
	Tools *[]*string `field:"required" json:"tools" yaml:"tools"`
}

