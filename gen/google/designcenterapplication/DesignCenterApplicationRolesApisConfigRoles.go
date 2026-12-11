package designcenterapplication


type DesignCenterApplicationRolesApisConfigRoles struct {
	// IAM role name, such as 'roles/editor'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#role DesignCenterApplication#role}
	Role *string `field:"required" json:"role" yaml:"role"`
}

