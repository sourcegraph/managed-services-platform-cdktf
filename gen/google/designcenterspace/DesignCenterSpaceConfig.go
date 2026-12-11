package designcenterspace

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type DesignCenterSpaceConfig struct {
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
	// The location of the space.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#location DesignCenterSpace#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The ID of the space.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#space_id DesignCenterSpace#space_id}
	SpaceId *string `field:"required" json:"spaceId" yaml:"spaceId"`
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#deletion_policy DesignCenterSpace#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// Description for the space.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#description DesignCenterSpace#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Display name for the space.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#display_name DesignCenterSpace#display_name}
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// Flag to enable Google opinionated shared templates.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#enable_gcp_shared_templates DesignCenterSpace#enable_gcp_shared_templates}
	EnableGcpSharedTemplates interface{} `field:"optional" json:"enableGcpSharedTemplates" yaml:"enableGcpSharedTemplates"`
	// An existing Google Cloud Storage bucket that you want to use instead of creating a new bucket during Application Design Center setup.
	//
	// If not
	// provided, a default bucket is created during setup. The bucket must exist
	// in the same project as the space. Format: {bucket_name}
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#gcs_bucket DesignCenterSpace#gcs_bucket}
	GcsBucket *string `field:"optional" json:"gcsBucket" yaml:"gcsBucket"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#id DesignCenterSpace#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#project DesignCenterSpace#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// Input only.
	//
	// Resource Manager tags to bind to the space at creation, as a
	// map of namespaced tag keys to tag value short names, for example
	// '{"123/environment" = "production"}'. For more information, see
	// https://cloud.google.com/resource-manager/docs/tags/tags-overview.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#tags DesignCenterSpace#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_space#timeouts DesignCenterSpace#timeouts}
	Timeouts *DesignCenterSpaceTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

