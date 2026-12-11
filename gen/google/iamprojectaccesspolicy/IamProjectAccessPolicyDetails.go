package iamprojectaccesspolicy


type IamProjectAccessPolicyDetails struct {
	// rules block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_project_access_policy#rules IamProjectAccessPolicy#rules}
	Rules interface{} `field:"required" json:"rules" yaml:"rules"`
}

