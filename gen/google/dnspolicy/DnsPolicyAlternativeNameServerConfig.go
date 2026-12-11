package dnspolicy


type DnsPolicyAlternativeNameServerConfig struct {
	// target_name_servers block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dns_policy#target_name_servers DnsPolicy#target_name_servers}
	TargetNameServers interface{} `field:"required" json:"targetNameServers" yaml:"targetNameServers"`
	// outbound_endpoints block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dns_policy#outbound_endpoints DnsPolicy#outbound_endpoints}
	OutboundEndpoints interface{} `field:"optional" json:"outboundEndpoints" yaml:"outboundEndpoints"`
}

