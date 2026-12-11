package designcenterapplication


type DesignCenterApplicationAttributesCriticality struct {
	// Criticality type. Possible values are 'MISSION_CRITICAL', 'HIGH', 'MEDIUM' and 'LOW'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#type DesignCenterApplication#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

