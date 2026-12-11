package vertexaionlineevaluator


type VertexAiOnlineEvaluatorConfigRandomSampling struct {
	// The percentage of traces to sample for evaluation. Must be an integer between 1 and 100.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_online_evaluator#percentage VertexAiOnlineEvaluator#percentage}
	Percentage *float64 `field:"required" json:"percentage" yaml:"percentage"`
}

