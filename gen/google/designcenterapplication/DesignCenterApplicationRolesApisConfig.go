package designcenterapplication


type DesignCenterApplicationRolesApisConfig struct {
	// The project ID to which these configurations apply.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#project_id DesignCenterApplication#project_id}
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// apis block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#apis DesignCenterApplication#apis}
	Apis interface{} `field:"optional" json:"apis" yaml:"apis"`
	// roles block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#roles DesignCenterApplication#roles}
	Roles interface{} `field:"optional" json:"roles" yaml:"roles"`
}

