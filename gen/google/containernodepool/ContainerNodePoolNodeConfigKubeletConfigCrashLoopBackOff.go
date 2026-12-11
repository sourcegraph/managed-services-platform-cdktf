package containernodepool


type ContainerNodePoolNodeConfigKubeletConfigCrashLoopBackOff struct {
	// The maximum duration the backoff delay can accrue to for container restarts.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/container_node_pool#max_container_restart_period ContainerNodePool#max_container_restart_period}
	MaxContainerRestartPeriod *string `field:"optional" json:"maxContainerRestartPeriod" yaml:"maxContainerRestartPeriod"`
}

