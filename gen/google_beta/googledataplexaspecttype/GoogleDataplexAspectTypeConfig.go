package googledataplexaspecttype

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type GoogleDataplexAspectTypeConfig struct {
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
	// The aspect type id of the aspect type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#aspect_type_id GoogleDataplexAspectType#aspect_type_id}
	AspectTypeId *string `field:"optional" json:"aspectTypeId" yaml:"aspectTypeId"`
	// Classifies the data stored by the aspect.
	//
	// 'DATA_CLASSIFICATION_UNSPECIFIED' denotes that the aspect contains only metadata
	// while 'METADATA_AND_DATA' indicates data derived content.
	// <br><br> Possible values: ["DATA_CLASSIFICATION_UNSPECIFIED", "METADATA_AND_DATA"]
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#data_classification GoogleDataplexAspectType#data_classification}
	DataClassification *string `field:"optional" json:"dataClassification" yaml:"dataClassification"`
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#deletion_policy GoogleDataplexAspectType#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// Description of the AspectType.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#description GoogleDataplexAspectType#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// User friendly display name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#display_name GoogleDataplexAspectType#display_name}
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#id GoogleDataplexAspectType#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// User-defined labels for the AspectType.
	//
	// **Note**: This field is non-authoritative, and will only manage the labels present in your configuration.
	// Please refer to the field 'effective_labels' for all of the labels present on the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#labels GoogleDataplexAspectType#labels}
	Labels *map[string]*string `field:"optional" json:"labels" yaml:"labels"`
	// The location where aspect type will be created in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#location GoogleDataplexAspectType#location}
	Location *string `field:"optional" json:"location" yaml:"location"`
	// MetadataTemplate of the Aspect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#metadata_template GoogleDataplexAspectType#metadata_template}
	MetadataTemplate *string `field:"optional" json:"metadataTemplate" yaml:"metadataTemplate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#project GoogleDataplexAspectType#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_aspect_type#timeouts GoogleDataplexAspectType#timeouts}
	Timeouts *GoogleDataplexAspectTypeTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

