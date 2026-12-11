package containernodepool


type ContainerNodePoolNodeConfigNodeImageConfig struct {
	// The Operating System image for the node pool.
	//
	// This is a private feature, please contact your Google account team for allowlisting this feature.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/container_node_pool#image ContainerNodePool#image}
	Image *string `field:"optional" json:"image" yaml:"image"`
	// The GCP project storing the Operating System image for the node pool.
	//
	// This is a private feature, please contact your Google account team for allowlisting this feature.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/container_node_pool#image_project ContainerNodePool#image_project}
	ImageProject *string `field:"optional" json:"imageProject" yaml:"imageProject"`
}

