package observabilityfoldersettings


type ObservabilityFolderSettingsTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/observability_folder_settings#create ObservabilityFolderSettings#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/observability_folder_settings#delete ObservabilityFolderSettings#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/observability_folder_settings#update ObservabilityFolderSettings#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

