package accesscontextmanagerserviceperimeters


type AccessContextManagerServicePerimetersServicePerimetersStatusVpcAccessibleServicesAllowedServicePatterns struct {
	// modifiers block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/access_context_manager_service_perimeters#modifiers AccessContextManagerServicePerimeters#modifiers}
	Modifiers interface{} `field:"optional" json:"modifiers" yaml:"modifiers"`
	// URL pattern to allow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/access_context_manager_service_perimeters#pattern AccessContextManagerServicePerimeters#pattern}
	Pattern *string `field:"optional" json:"pattern" yaml:"pattern"`
	// Supported service to allow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/access_context_manager_service_perimeters#service AccessContextManagerServicePerimeters#service}
	Service *string `field:"optional" json:"service" yaml:"service"`
}

