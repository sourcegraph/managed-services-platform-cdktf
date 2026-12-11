package datalineageopenlineagejob


type DataLineageOpenLineageJobOutputColumnLineageDatasetInputTransformation struct {
	// Transformation type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/data_lineage_open_lineage_job#type DataLineageOpenLineageJob#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Transformation subtype.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/data_lineage_open_lineage_job#subtype DataLineageOpenLineageJob#subtype}
	Subtype *string `field:"optional" json:"subtype" yaml:"subtype"`
}

