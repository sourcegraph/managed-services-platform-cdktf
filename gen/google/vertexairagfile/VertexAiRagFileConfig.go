package vertexairagfile

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type VertexAiRagFileConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktf.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktf.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktf.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktf.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The ID of the RagCorpus to import the file into, for example the 'name' attribute of a 'google_vertex_ai_rag_corpus' resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#rag_corpus VertexAiRagFile#rag_corpus}
	RagCorpus *string `field:"required" json:"ragCorpus" yaml:"ragCorpus"`
	// The region of the RagCorpus. eg europe-west4.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#region VertexAiRagFile#region}
	Region *string `field:"required" json:"region" yaml:"region"`
	// Whether Terraform will be prevented from destroying the instance.
	//
	// Defaults to "DELETE".
	// When a 'terraform destroy' or 'terraform apply' would delete the instance,
	// the command will fail if this field is set to "PREVENT" in Terraform state.
	// When set to "ABANDON", the command will remove the resource from Terraform
	// management without updating or deleting the resource in the API.
	// When set to "DELETE", deleting the resource is allowed.
	//
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#deletion_policy VertexAiRagFile#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// gcs_source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#gcs_source VertexAiRagFile#gcs_source}
	GcsSource *VertexAiRagFileGcsSource `field:"optional" json:"gcsSource" yaml:"gcsSource"`
	// google_drive_source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#google_drive_source VertexAiRagFile#google_drive_source}
	GoogleDriveSource *VertexAiRagFileGoogleDriveSource `field:"optional" json:"googleDriveSource" yaml:"googleDriveSource"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#id VertexAiRagFile#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The maximum number of queries per minute that the import is allowed to make to the embedding model specified on the RagCorpus.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#max_embedding_requests_per_min VertexAiRagFile#max_embedding_requests_per_min}
	MaxEmbeddingRequestsPerMin *float64 `field:"optional" json:"maxEmbeddingRequestsPerMin" yaml:"maxEmbeddingRequestsPerMin"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#project VertexAiRagFile#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// rag_file_parsing_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#rag_file_parsing_config VertexAiRagFile#rag_file_parsing_config}
	RagFileParsingConfig *VertexAiRagFileRagFileParsingConfig `field:"optional" json:"ragFileParsingConfig" yaml:"ragFileParsingConfig"`
	// rag_file_transformation_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#rag_file_transformation_config VertexAiRagFile#rag_file_transformation_config}
	RagFileTransformationConfig *VertexAiRagFileRagFileTransformationConfig `field:"optional" json:"ragFileTransformationConfig" yaml:"ragFileTransformationConfig"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#timeouts VertexAiRagFile#timeouts}
	Timeouts *VertexAiRagFileTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

