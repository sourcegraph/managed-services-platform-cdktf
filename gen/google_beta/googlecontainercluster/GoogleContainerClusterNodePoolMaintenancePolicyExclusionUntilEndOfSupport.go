package googlecontainercluster


type GoogleContainerClusterNodePoolMaintenancePolicyExclusionUntilEndOfSupport struct {
	// Whether to enable the maintenance exclusion until the end of support for this NodePool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_container_cluster#enabled GoogleContainerCluster#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

