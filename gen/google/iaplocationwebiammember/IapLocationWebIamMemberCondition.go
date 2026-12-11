package iaplocationwebiammember


type IapLocationWebIamMemberCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_location_web_iam_member#expression IapLocationWebIamMember#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_location_web_iam_member#title IapLocationWebIamMember#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/iap_location_web_iam_member#description IapLocationWebIamMember#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

