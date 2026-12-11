package biglakehivedatabaseiambinding


type BiglakeHiveDatabaseIamBindingCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_database_iam_binding#expression BiglakeHiveDatabaseIamBinding#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_database_iam_binding#title BiglakeHiveDatabaseIamBinding#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_database_iam_binding#description BiglakeHiveDatabaseIamBinding#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

