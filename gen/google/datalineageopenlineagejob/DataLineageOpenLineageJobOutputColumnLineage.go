package datalineageopenlineagejob


type DataLineageOpenLineageJobOutputColumnLineage struct {
	// field block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/data_lineage_open_lineage_job#field DataLineageOpenLineageJob#field}
	Field interface{} `field:"required" json:"field" yaml:"field"`
	// dataset_input block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/data_lineage_open_lineage_job#dataset_input DataLineageOpenLineageJob#dataset_input}
	DatasetInput interface{} `field:"optional" json:"datasetInput" yaml:"datasetInput"`
}

