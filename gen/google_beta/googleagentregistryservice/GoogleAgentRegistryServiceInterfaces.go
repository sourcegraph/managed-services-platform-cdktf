package googleagentregistryservice


type GoogleAgentRegistryServiceInterfaces struct {
	// The protocol binding of the interface. Possible values: ["JSONRPC", "GRPC", "HTTP_JSON"].
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_agent_registry_service#protocol_binding GoogleAgentRegistryService#protocol_binding}
	ProtocolBinding *string `field:"required" json:"protocolBinding" yaml:"protocolBinding"`
	// The destination URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_agent_registry_service#url GoogleAgentRegistryService#url}
	Url *string `field:"required" json:"url" yaml:"url"`
}

