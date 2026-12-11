package iapagentregistryagentiambinding


type IapAgentRegistryAgentIamBindingCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_agent_registry_agent_iam_binding#expression IapAgentRegistryAgentIamBinding#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_agent_registry_agent_iam_binding#title IapAgentRegistryAgentIamBinding#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_agent_registry_agent_iam_binding#description IapAgentRegistryAgentIamBinding#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

