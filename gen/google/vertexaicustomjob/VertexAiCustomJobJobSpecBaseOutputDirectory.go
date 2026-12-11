package vertexaicustomjob


type VertexAiCustomJobJobSpecBaseOutputDirectory struct {
	// Cloud Storage folder URL to store the output.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#output_uri_prefix VertexAiCustomJob#output_uri_prefix}
	OutputUriPrefix *string `field:"required" json:"outputUriPrefix" yaml:"outputUriPrefix"`
}

