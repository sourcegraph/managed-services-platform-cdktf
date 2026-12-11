package biglakehivetable


type BiglakeHiveTableStorageDescriptorSkewedInfoSkewedKeyValuesLocations struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_table#location BiglakeHiveTable#location}.
	Location *string `field:"required" json:"location" yaml:"location"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/biglake_hive_table#values BiglakeHiveTable#values}.
	Values *[]*string `field:"required" json:"values" yaml:"values"`
}

