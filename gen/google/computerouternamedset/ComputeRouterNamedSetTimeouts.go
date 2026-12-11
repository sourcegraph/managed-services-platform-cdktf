package computerouternamedset


type ComputeRouterNamedSetTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_router_named_set#create ComputeRouterNamedSet#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_router_named_set#delete ComputeRouterNamedSet#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_router_named_set#update ComputeRouterNamedSet#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

