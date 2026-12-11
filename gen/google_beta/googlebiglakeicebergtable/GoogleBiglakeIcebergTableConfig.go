package googlebiglakeicebergtable

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type GoogleBiglakeIcebergTableConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktf.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktf.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktf.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktf.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The name of the IcebergCatalog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#catalog GoogleBiglakeIcebergTable#catalog}
	Catalog *string `field:"required" json:"catalog" yaml:"catalog"`
	// The name of the table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#name GoogleBiglakeIcebergTable#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The parent namespace of the table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#namespace GoogleBiglakeIcebergTable#namespace}
	Namespace *string `field:"required" json:"namespace" yaml:"namespace"`
	// schema block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#schema GoogleBiglakeIcebergTable#schema}
	Schema *GoogleBiglakeIcebergTableSchema `field:"required" json:"schema" yaml:"schema"`
	// Whether Terraform will be prevented from destroying the instance.
	//
	// Defaults to "DELETE".
	// When a 'terraform destroy' or 'terraform apply' would delete the instance,
	// the command will fail if this field is set to "PREVENT" in Terraform state.
	// When set to "ABANDON", the command will remove the resource from Terraform
	// management without updating or deleting the resource in the API.
	// When set to "DELETE", deleting the resource is allowed.
	//
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#deletion_policy GoogleBiglakeIcebergTable#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#id GoogleBiglakeIcebergTable#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The location of the table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#location GoogleBiglakeIcebergTable#location}
	Location *string `field:"optional" json:"location" yaml:"location"`
	// partition_spec block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#partition_spec GoogleBiglakeIcebergTable#partition_spec}
	PartitionSpec *GoogleBiglakeIcebergTablePartitionSpec `field:"optional" json:"partitionSpec" yaml:"partitionSpec"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#project GoogleBiglakeIcebergTable#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// User-defined properties for the table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#properties GoogleBiglakeIcebergTable#properties}
	Properties *map[string]*string `field:"optional" json:"properties" yaml:"properties"`
	// sort_order block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#sort_order GoogleBiglakeIcebergTable#sort_order}
	SortOrder *GoogleBiglakeIcebergTableSortOrder `field:"optional" json:"sortOrder" yaml:"sortOrder"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_table#timeouts GoogleBiglakeIcebergTable#timeouts}
	Timeouts *GoogleBiglakeIcebergTableTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

