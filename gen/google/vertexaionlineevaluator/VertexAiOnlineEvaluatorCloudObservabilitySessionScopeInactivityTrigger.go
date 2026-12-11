package vertexaionlineevaluator


type VertexAiOnlineEvaluatorCloudObservabilitySessionScopeInactivityTrigger struct {
	// The amount of time that must pass with no new traces before a session is considered ready for evaluation.
	//
	// Must be a positive
	// duration no greater than 7 days (604800 seconds), e.g. "3600s".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_online_evaluator#threshold VertexAiOnlineEvaluator#threshold}
	Threshold *string `field:"required" json:"threshold" yaml:"threshold"`
}

