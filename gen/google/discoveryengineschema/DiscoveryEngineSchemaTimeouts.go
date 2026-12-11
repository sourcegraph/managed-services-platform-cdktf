package discoveryengineschema


type DiscoveryEngineSchemaTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_schema#create DiscoveryEngineSchema#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_schema#delete DiscoveryEngineSchema#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_schema#update DiscoveryEngineSchema#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

