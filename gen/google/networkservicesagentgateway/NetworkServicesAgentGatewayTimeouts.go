package networkservicesagentgateway


type NetworkServicesAgentGatewayTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/network_services_agent_gateway#create NetworkServicesAgentGateway#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/network_services_agent_gateway#delete NetworkServicesAgentGateway#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/network_services_agent_gateway#update NetworkServicesAgentGateway#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

