package bigqueryroutineiammember


type BigqueryRoutineIamMemberCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/bigquery_routine_iam_member#expression BigqueryRoutineIamMember#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/bigquery_routine_iam_member#title BigqueryRoutineIamMember#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/bigquery_routine_iam_member#description BigqueryRoutineIamMember#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

