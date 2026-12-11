package iamorganizationaccesspolicy


type IamOrganizationAccessPolicyDetailsRulesConditions struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_organization_access_policy#service IamOrganizationAccessPolicy#service}.
	Service *string `field:"required" json:"service" yaml:"service"`
	// Textual representation of an expression in Common Expression Language syntax.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_organization_access_policy#expression IamOrganizationAccessPolicy#expression}
	Expression *string `field:"optional" json:"expression" yaml:"expression"`
}

