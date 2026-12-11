package resourcemanagerboundary


type ResourceManagerBoundaryTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_boundary#create ResourceManagerBoundary#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_boundary#delete ResourceManagerBoundary#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_boundary#update ResourceManagerBoundary#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

