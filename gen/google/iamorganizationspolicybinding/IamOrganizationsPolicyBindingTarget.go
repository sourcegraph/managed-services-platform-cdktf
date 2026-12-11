package iamorganizationspolicybinding


type IamOrganizationsPolicyBindingTarget struct {
	// Immutable.
	//
	// Full Resource Name of the principal set used for principal access boundary policy bindings.
	// Examples for each one of the following supported principal set types:
	// * Organization '//cloudresourcemanager.googleapis.com/organizations/ORGANIZATION_ID'
	// * Workforce Identity: '//iam.googleapis.com/locations/global/workforcePools/WORKFORCE_POOL_ID'
	// * Workspace Identity: '//iam.googleapis.com/locations/global/workspace/WORKSPACE_ID'
	// It must be parent by the policy binding's parent (the organization).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_organizations_policy_binding#principal_set IamOrganizationsPolicyBinding#principal_set}
	PrincipalSet *string `field:"optional" json:"principalSet" yaml:"principalSet"`
	// Immutable.
	//
	// Full Resource Name of the resource used for access policy bindings.
	// Use this together with 'policy_kind = "ACCESS"'. Examples:
	// * Organization: '//cloudresourcemanager.googleapis.com/organizations/ORGANIZATION_ID'
	// It must be the policy binding's parent (the organization).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_organizations_policy_binding#resource IamOrganizationsPolicyBinding#resource}
	Resource *string `field:"optional" json:"resource" yaml:"resource"`
}

