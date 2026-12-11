package iamfolderaccesspolicy


type IamFolderAccessPolicyDetailsRulesConditions struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_folder_access_policy#service IamFolderAccessPolicy#service}.
	Service *string `field:"required" json:"service" yaml:"service"`
	// Textual representation of an expression in Common Expression Language syntax.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_folder_access_policy#expression IamFolderAccessPolicy#expression}
	Expression *string `field:"optional" json:"expression" yaml:"expression"`
}

