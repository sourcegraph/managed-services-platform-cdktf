package googlechronicleparser


type GoogleChronicleParserVersionInfo struct {
	// Signifies if the parser is disabled for auto upgrade.
	//
	// If true, the parser
	// will not be upgraded by the auto upgrade process.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_chronicle_parser#auto_upgrade_disabled GoogleChronicleParser#auto_upgrade_disabled}
	AutoUpgradeDisabled interface{} `field:"required" json:"autoUpgradeDisabled" yaml:"autoUpgradeDisabled"`
}

