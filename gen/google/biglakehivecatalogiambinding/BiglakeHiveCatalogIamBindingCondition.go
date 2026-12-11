package biglakehivecatalogiambinding


type BiglakeHiveCatalogIamBindingCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_catalog_iam_binding#expression BiglakeHiveCatalogIamBinding#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_catalog_iam_binding#title BiglakeHiveCatalogIamBinding#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_catalog_iam_binding#description BiglakeHiveCatalogIamBinding#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

