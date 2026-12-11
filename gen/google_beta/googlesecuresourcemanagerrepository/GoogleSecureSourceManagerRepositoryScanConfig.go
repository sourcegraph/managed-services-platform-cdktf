package googlesecuresourcemanagerrepository


type GoogleSecureSourceManagerRepositoryScanConfig struct {
	// secret_scan_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_secure_source_manager_repository#secret_scan_config GoogleSecureSourceManagerRepository#secret_scan_config}
	SecretScanConfig *GoogleSecureSourceManagerRepositoryScanConfigSecretScanConfig `field:"optional" json:"secretScanConfig" yaml:"secretScanConfig"`
}

