package gkehubrolloutsequence


type GkeHubRolloutSequenceAutoUpgradeConfig struct {
	// rollout_creation_scope block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/gke_hub_rollout_sequence#rollout_creation_scope GkeHubRolloutSequence#rollout_creation_scope}
	RolloutCreationScope *GkeHubRolloutSequenceAutoUpgradeConfigRolloutCreationScope `field:"optional" json:"rolloutCreationScope" yaml:"rolloutCreationScope"`
}

