package googlecomputezonevmextensionpolicy


type GoogleComputeZoneVmExtensionPolicyInstanceSelectorsLabelSelector struct {
	// A map of key-value pairs representing VM labels.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_compute_zone_vm_extension_policy#inclusion_labels GoogleComputeZoneVmExtensionPolicy#inclusion_labels}
	InclusionLabels *map[string]*string `field:"optional" json:"inclusionLabels" yaml:"inclusionLabels"`
}

