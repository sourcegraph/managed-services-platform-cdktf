package googlebiglakehivetable


type GoogleBiglakeHiveTableStorageDescriptorColumns struct {
	// Name of the field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_hive_table#name GoogleBiglakeHiveTable#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Type of the field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_hive_table#type GoogleBiglakeHiveTable#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Comment of the field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_hive_table#comment GoogleBiglakeHiveTable#comment}
	Comment *string `field:"optional" json:"comment" yaml:"comment"`
}

