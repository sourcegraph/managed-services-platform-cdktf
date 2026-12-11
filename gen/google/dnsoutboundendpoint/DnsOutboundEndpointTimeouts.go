package dnsoutboundendpoint


type DnsOutboundEndpointTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dns_outbound_endpoint#create DnsOutboundEndpoint#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dns_outbound_endpoint#delete DnsOutboundEndpoint#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dns_outbound_endpoint#update DnsOutboundEndpoint#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

