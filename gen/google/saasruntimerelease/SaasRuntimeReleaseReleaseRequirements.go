package saasruntimerelease


type SaasRuntimeReleaseReleaseRequirements struct {
	// A list of releases from which a unit can be upgraded to this one (optional).
	//
	// If left empty no constraints will be applied. When provided,
	// unit upgrade requests to this release will check and enforce this
	// constraint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_release#upgradeable_from_releases SaasRuntimeRelease#upgradeable_from_releases}
	UpgradeableFromReleases *[]*string `field:"optional" json:"upgradeableFromReleases" yaml:"upgradeableFromReleases"`
}

