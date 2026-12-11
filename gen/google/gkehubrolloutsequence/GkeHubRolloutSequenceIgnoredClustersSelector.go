package gkehubrolloutsequence


type GkeHubRolloutSequenceIgnoredClustersSelector struct {
	// The label selector must be a valid CEL (Common Expression Language) expression which evaluates resource.labels.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gke_hub_rollout_sequence#label_selector GkeHubRolloutSequence#label_selector}
	LabelSelector *string `field:"required" json:"labelSelector" yaml:"labelSelector"`
}

