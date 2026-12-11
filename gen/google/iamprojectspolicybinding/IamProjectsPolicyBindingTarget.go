package iamprojectspolicybinding


type IamProjectsPolicyBindingTarget struct {
	// Immutable.
	//
	// Full Resource Name of the principal set used for principal access boundary policy bindings.
	// Examples for each one of the following supported principal set types:
	// * Project:
	//   * '//cloudresourcemanager.googleapis.com/projects/PROJECT_NUMBER'
	//   * '//cloudresourcemanager.googleapis.com/projects/PROJECT_ID'
	// * Workload Identity Pool: '//iam.googleapis.com/projects/PROJECT_NUMBER/locations/LOCATION/workloadIdentityPools/WORKLOAD_POOL_ID'
	// It must be parent by the policy binding's parent (the project).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_projects_policy_binding#principal_set IamProjectsPolicyBinding#principal_set}
	PrincipalSet *string `field:"optional" json:"principalSet" yaml:"principalSet"`
	// Immutable.
	//
	// Full Resource Name of the resource used for access policy bindings.
	// Use this together with 'policy_kind = "ACCESS"'. Examples:
	// * Project:
	//   * '//cloudresourcemanager.googleapis.com/projects/PROJECT_NUMBER'
	//   * '//cloudresourcemanager.googleapis.com/projects/PROJECT_ID'
	// It must be the policy binding's parent (the project).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iam_projects_policy_binding#resource IamProjectsPolicyBinding#resource}
	Resource *string `field:"optional" json:"resource" yaml:"resource"`
}

