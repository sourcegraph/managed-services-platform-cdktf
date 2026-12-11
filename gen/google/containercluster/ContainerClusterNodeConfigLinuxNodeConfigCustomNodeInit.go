package containercluster


type ContainerClusterNodeConfigLinuxNodeConfigCustomNodeInit struct {
	// init_script block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/container_cluster#init_script ContainerCluster#init_script}
	InitScript *ContainerClusterNodeConfigLinuxNodeConfigCustomNodeInitInitScript `field:"optional" json:"initScript" yaml:"initScript"`
}

