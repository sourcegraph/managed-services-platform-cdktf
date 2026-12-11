package iaplocationwebiambinding


type IapLocationWebIamBindingCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_location_web_iam_binding#expression IapLocationWebIamBinding#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_location_web_iam_binding#title IapLocationWebIamBinding#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_location_web_iam_binding#description IapLocationWebIamBinding#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

