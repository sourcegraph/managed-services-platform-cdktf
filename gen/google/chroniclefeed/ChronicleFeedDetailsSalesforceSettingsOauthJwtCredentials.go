package chroniclefeed


type ChronicleFeedDetailsSalesforceSettingsOauthJwtCredentials struct {
	// claims block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_feed#claims ChronicleFeed#claims}
	Claims *ChronicleFeedDetailsSalesforceSettingsOauthJwtCredentialsClaims `field:"optional" json:"claims" yaml:"claims"`
	// rs_credentials block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_feed#rs_credentials ChronicleFeed#rs_credentials}
	RsCredentials *ChronicleFeedDetailsSalesforceSettingsOauthJwtCredentialsRsCredentials `field:"optional" json:"rsCredentials" yaml:"rsCredentials"`
	// Token endpoint to get the OAuth token from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_feed#token_endpoint ChronicleFeed#token_endpoint}
	TokenEndpoint *string `field:"optional" json:"tokenEndpoint" yaml:"tokenEndpoint"`
}

