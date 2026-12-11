package bigqueryroutineiambinding


type BigqueryRoutineIamBindingCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/bigquery_routine_iam_binding#expression BigqueryRoutineIamBinding#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/bigquery_routine_iam_binding#title BigqueryRoutineIamBinding#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/bigquery_routine_iam_binding#description BigqueryRoutineIamBinding#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

