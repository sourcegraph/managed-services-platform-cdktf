package vertexaitrainingpipeline


type VertexAiTrainingPipelineModelToUploadContainerSpecEnv struct {
	// The name of the environment variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_training_pipeline#name VertexAiTrainingPipeline#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the environment variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_training_pipeline#value VertexAiTrainingPipeline#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

