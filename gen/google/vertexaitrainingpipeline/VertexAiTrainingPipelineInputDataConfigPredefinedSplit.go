package vertexaitrainingpipeline


type VertexAiTrainingPipelineInputDataConfigPredefinedSplit struct {
	// The key is a name of one of the Dataset's data columns.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_training_pipeline#key VertexAiTrainingPipeline#key}
	Key *string `field:"required" json:"key" yaml:"key"`
}

