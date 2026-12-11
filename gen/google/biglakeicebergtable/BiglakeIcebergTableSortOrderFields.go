package biglakeicebergtable


type BiglakeIcebergTableSortOrderFields struct {
	// The sort direction for the sort field. Possible values: "asc", "desc".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_iceberg_table#direction BiglakeIcebergTable#direction}
	Direction *string `field:"required" json:"direction" yaml:"direction"`
	// The null ordering for the sort field. Possible values: "nulls-first", "nulls-last".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_iceberg_table#null_order BiglakeIcebergTable#null_order}
	NullOrder *string `field:"required" json:"nullOrder" yaml:"nullOrder"`
	// The source field ID for the sort field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_iceberg_table#source_id BiglakeIcebergTable#source_id}
	SourceId *float64 `field:"required" json:"sourceId" yaml:"sourceId"`
	// The transform to apply to the source field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_iceberg_table#transform BiglakeIcebergTable#transform}
	Transform *string `field:"required" json:"transform" yaml:"transform"`
}

