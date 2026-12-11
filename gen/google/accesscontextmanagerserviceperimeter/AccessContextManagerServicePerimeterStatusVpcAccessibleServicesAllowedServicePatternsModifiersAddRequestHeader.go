package accesscontextmanagerserviceperimeter


type AccessContextManagerServicePerimeterStatusVpcAccessibleServicesAllowedServicePatternsModifiersAddRequestHeader struct {
	// HTTP header key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/access_context_manager_service_perimeter#key AccessContextManagerServicePerimeter#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// HTTP header value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/access_context_manager_service_perimeter#value AccessContextManagerServicePerimeter#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

