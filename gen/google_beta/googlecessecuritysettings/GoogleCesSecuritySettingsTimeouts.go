package googlecessecuritysettings


type GoogleCesSecuritySettingsTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_security_settings#create GoogleCesSecuritySettings#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_security_settings#delete GoogleCesSecuritySettings#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_security_settings#update GoogleCesSecuritySettings#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

