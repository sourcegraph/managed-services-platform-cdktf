package resourcemanagercapabilityconfig


type ResourceManagerCapabilityConfigTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_capability_config#create ResourceManagerCapabilityConfigA#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_capability_config#delete ResourceManagerCapabilityConfigA#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_capability_config#update ResourceManagerCapabilityConfigA#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

