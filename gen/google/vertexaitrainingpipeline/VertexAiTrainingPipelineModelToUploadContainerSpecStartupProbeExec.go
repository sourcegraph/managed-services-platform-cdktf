package vertexaitrainingpipeline


type VertexAiTrainingPipelineModelToUploadContainerSpecStartupProbeExec struct {
	// Command is the command line to execute inside the container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_training_pipeline#command VertexAiTrainingPipeline#command}
	Command *[]*string `field:"optional" json:"command" yaml:"command"`
}

