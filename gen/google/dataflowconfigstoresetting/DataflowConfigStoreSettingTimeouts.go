package dataflowconfigstoresetting


type DataflowConfigStoreSettingTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataflow_config_store_setting#create DataflowConfigStoreSetting#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataflow_config_store_setting#delete DataflowConfigStoreSetting#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataflow_config_store_setting#update DataflowConfigStoreSetting#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

