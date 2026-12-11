package vertexaitrainingpipeline


type VertexAiTrainingPipelineInputDataConfigGcsDestination struct {
	// The Cloud Storage URI prefix to write to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_training_pipeline#output_uri_prefix VertexAiTrainingPipeline#output_uri_prefix}
	OutputUriPrefix *string `field:"required" json:"outputUriPrefix" yaml:"outputUriPrefix"`
}

