package googlefirestorefield

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type GoogleFirestoreFieldConfig struct {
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
	// The id of the collection group to configure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#collection GoogleFirestoreField#collection}
	Collection *string `field:"required" json:"collection" yaml:"collection"`
	// The id of the field to configure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#field GoogleFirestoreField#field}
	Field *string `field:"required" json:"field" yaml:"field"`
	// The Firestore database id. Defaults to '"(default)"'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#database GoogleFirestoreField#database}
	Database *string `field:"optional" json:"database" yaml:"database"`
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#deletion_policy GoogleFirestoreField#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#id GoogleFirestoreField#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// index_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#index_config GoogleFirestoreField#index_config}
	IndexConfig *GoogleFirestoreFieldIndexConfig `field:"optional" json:"indexConfig" yaml:"indexConfig"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#project GoogleFirestoreField#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// Whether to skip waiting for the field operation to complete.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#skip_wait GoogleFirestoreField#skip_wait}
	SkipWait interface{} `field:"optional" json:"skipWait" yaml:"skipWait"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#timeouts GoogleFirestoreField#timeouts}
	Timeouts *GoogleFirestoreFieldTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// ttl_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_field#ttl_config GoogleFirestoreField#ttl_config}
	TtlConfig *GoogleFirestoreFieldTtlConfig `field:"optional" json:"ttlConfig" yaml:"ttlConfig"`
}

