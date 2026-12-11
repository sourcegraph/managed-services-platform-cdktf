package iamfolderaccesspolicy


type IamFolderAccessPolicyTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/iam_folder_access_policy#create IamFolderAccessPolicy#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/iam_folder_access_policy#delete IamFolderAccessPolicy#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/iam_folder_access_policy#update IamFolderAccessPolicy#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

