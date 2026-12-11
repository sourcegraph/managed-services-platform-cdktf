package iamorganizationaccesspolicy


type IamOrganizationAccessPolicyDetails struct {
	// rules block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/iam_organization_access_policy#rules IamOrganizationAccessPolicy#rules}
	Rules interface{} `field:"required" json:"rules" yaml:"rules"`
}

