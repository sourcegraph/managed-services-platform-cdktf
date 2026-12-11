package chroniclefeed


type ChronicleFeedDetailsTrellixHxHostsSettingsAuthentication struct {
	// msso block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_feed#msso ChronicleFeed#msso}
	Msso *ChronicleFeedDetailsTrellixHxHostsSettingsAuthenticationMsso `field:"optional" json:"msso" yaml:"msso"`
	// trellix_iam block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_feed#trellix_iam ChronicleFeed#trellix_iam}
	TrellixIam *ChronicleFeedDetailsTrellixHxHostsSettingsAuthenticationTrellixIam `field:"optional" json:"trellixIam" yaml:"trellixIam"`
}

