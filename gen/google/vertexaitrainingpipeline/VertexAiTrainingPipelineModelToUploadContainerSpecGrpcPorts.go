package vertexaitrainingpipeline


type VertexAiTrainingPipelineModelToUploadContainerSpecGrpcPorts struct {
	// The number of the port on the container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_training_pipeline#container_port VertexAiTrainingPipeline#container_port}
	ContainerPort *float64 `field:"required" json:"containerPort" yaml:"containerPort"`
}

