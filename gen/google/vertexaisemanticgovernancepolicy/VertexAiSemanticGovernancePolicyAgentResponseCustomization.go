package vertexaisemanticgovernancepolicy


type VertexAiSemanticGovernancePolicyAgentResponseCustomization struct {
	// Custom message shown to the end user when the policy check results in a denial.
	//
	// Use this
	// to explain the rationale to the user. Max 1000 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_semantic_governance_policy#denial_message VertexAiSemanticGovernancePolicy#denial_message}
	DenialMessage *string `field:"optional" json:"denialMessage" yaml:"denialMessage"`
}

