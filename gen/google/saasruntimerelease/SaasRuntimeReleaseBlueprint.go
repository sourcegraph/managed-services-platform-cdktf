package saasruntimerelease


type SaasRuntimeReleaseBlueprint struct {
	// URI to a blueprint used by the Unit (required unless unitKind or release is set).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_release#package SaasRuntimeRelease#package}
	Package *string `field:"optional" json:"package" yaml:"package"`
}

