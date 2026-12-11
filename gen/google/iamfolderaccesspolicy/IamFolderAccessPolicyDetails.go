package iamfolderaccesspolicy


type IamFolderAccessPolicyDetails struct {
	// rules block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_folder_access_policy#rules IamFolderAccessPolicy#rules}
	Rules interface{} `field:"required" json:"rules" yaml:"rules"`
}

