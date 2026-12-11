package designcenterapplication


type DesignCenterApplicationConnectionConfigsDestinationComponentParameters struct {
	// The key of the parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#key DesignCenterApplication#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// The value of the parameter, as a JSON-encoded string. Use 'jsonencode()' to set it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#value DesignCenterApplication#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
}

