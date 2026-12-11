package vertexairagfile


type VertexAiRagFileGoogleDriveSourceResourceIds struct {
	// The ID of the Google Drive file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#resource_id VertexAiRagFile#resource_id}
	ResourceId *string `field:"required" json:"resourceId" yaml:"resourceId"`
	// The type of the Google Drive resource.
	//
	// Only individual files are
	// supported because each resource manages one RagFile. Default value: "RESOURCE_TYPE_FILE" Possible values: ["RESOURCE_TYPE_FILE"]
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#resource_type VertexAiRagFile#resource_type}
	ResourceType *string `field:"optional" json:"resourceType" yaml:"resourceType"`
}

