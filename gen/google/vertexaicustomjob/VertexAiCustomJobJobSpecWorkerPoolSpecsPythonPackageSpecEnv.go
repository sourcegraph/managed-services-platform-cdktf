package vertexaicustomjob


type VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnv struct {
	// Name of the environment variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#name VertexAiCustomJob#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Value of the environment variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#value VertexAiCustomJob#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

