package backupdrautoprotectionpolicybinding

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type BackupDrAutoProtectionPolicyBindingConfig struct {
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
	// The ID of the binding. This becomes the final component of the binding's resource name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#auto_protection_policy_binding_id BackupDrAutoProtectionPolicyBinding#auto_protection_policy_binding_id}
	AutoProtectionPolicyBindingId *string `field:"required" json:"autoProtectionPolicyBindingId" yaml:"autoProtectionPolicyBindingId"`
	// The ID of the auto protection policy to bind.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#auto_protection_policy_id BackupDrAutoProtectionPolicyBinding#auto_protection_policy_id}
	AutoProtectionPolicyId *string `field:"required" json:"autoProtectionPolicyId" yaml:"autoProtectionPolicyId"`
	// The location of the auto protection policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#location BackupDrAutoProtectionPolicyBinding#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The container that the policy is applied to, in the format 'projects/{project}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#scope BackupDrAutoProtectionPolicyBinding#scope}
	Scope *string `field:"required" json:"scope" yaml:"scope"`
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#deletion_policy BackupDrAutoProtectionPolicyBinding#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#id BackupDrAutoProtectionPolicyBinding#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#project BackupDrAutoProtectionPolicyBinding#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#timeouts BackupDrAutoProtectionPolicyBinding#timeouts}
	Timeouts *BackupDrAutoProtectionPolicyBindingTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Whether Terraform should wait for the binding and all associated background resource unprotection operations to be completely deleted before returning.
	//
	// Setting
	// 'wait_for_delete = true' will block the Terraform script/execution until all resources
	// are unprotected and the binding is fully removed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy_binding#wait_for_delete BackupDrAutoProtectionPolicyBinding#wait_for_delete}
	WaitForDelete interface{} `field:"optional" json:"waitForDelete" yaml:"waitForDelete"`
}

