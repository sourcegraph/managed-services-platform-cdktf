package containercluster


type ContainerClusterNodePoolNodeConfigLinuxNodeConfigCustomNodeInit struct {
	// init_script block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/container_cluster#init_script ContainerCluster#init_script}
	InitScript *ContainerClusterNodePoolNodeConfigLinuxNodeConfigCustomNodeInitInitScript `field:"optional" json:"initScript" yaml:"initScript"`
}

