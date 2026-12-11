package chroniclefeed


type ChronicleFeedDetailsGoogleCloudIdentityDevicesSettings struct {
	// API Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_feed#api_version ChronicleFeed#api_version}
	ApiVersion *string `field:"optional" json:"apiVersion" yaml:"apiVersion"`
	// authentication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_feed#authentication ChronicleFeed#authentication}
	Authentication *ChronicleFeedDetailsGoogleCloudIdentityDevicesSettingsAuthentication `field:"optional" json:"authentication" yaml:"authentication"`
}

