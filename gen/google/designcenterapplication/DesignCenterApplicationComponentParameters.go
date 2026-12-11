package designcenterapplication


type DesignCenterApplicationComponentParameters struct {
	// The URI of the component that the parameters belong to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#component DesignCenterApplication#component}
	Component *string `field:"required" json:"component" yaml:"component"`
	// parameters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#parameters DesignCenterApplication#parameters}
	Parameters interface{} `field:"optional" json:"parameters" yaml:"parameters"`
}

