package discoveryenginedataconnector


type DiscoveryEngineDataConnectorMetadata struct {
	// The party that authored the connector, e.g. "Google" or a third-party provider name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_data_connector#author DiscoveryEngineDataConnector#author}
	Author *string `field:"optional" json:"author" yaml:"author"`
	// Human-readable description of the connector.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_data_connector#description DiscoveryEngineDataConnector#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Free-form, multi-line note about the connector's capabilities.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_data_connector#note DiscoveryEngineDataConnector#note}
	Note *string `field:"optional" json:"note" yaml:"note"`
	// Short, subtitle-length description of the connector.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_data_connector#short_description DiscoveryEngineDataConnector#short_description}
	ShortDescription *string `field:"optional" json:"shortDescription" yaml:"shortDescription"`
	// Display title of the connector.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/discovery_engine_data_connector#title DiscoveryEngineDataConnector#title}
	Title *string `field:"optional" json:"title" yaml:"title"`
}

