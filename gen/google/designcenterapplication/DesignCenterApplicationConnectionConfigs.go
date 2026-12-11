package designcenterapplication


type DesignCenterApplicationConnectionConfigs struct {
	// The URI of the connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#connection_uri DesignCenterApplication#connection_uri}
	ConnectionUri *string `field:"required" json:"connectionUri" yaml:"connectionUri"`
	// destination_component_parameters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#destination_component_parameters DesignCenterApplication#destination_component_parameters}
	DestinationComponentParameters interface{} `field:"optional" json:"destinationComponentParameters" yaml:"destinationComponentParameters"`
	// source_component_parameters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#source_component_parameters DesignCenterApplication#source_component_parameters}
	SourceComponentParameters interface{} `field:"optional" json:"sourceComponentParameters" yaml:"sourceComponentParameters"`
}

