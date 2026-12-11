package cloudrunv2instanceiammember


type CloudRunV2InstanceIamMemberCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_run_v2_instance_iam_member#expression CloudRunV2InstanceIamMember#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_run_v2_instance_iam_member#title CloudRunV2InstanceIamMember#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_run_v2_instance_iam_member#description CloudRunV2InstanceIamMember#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

