package designcenterapplication


type DesignCenterApplicationCompositeApplicationParameters struct {
	// A map from a component URI to the service account that deploys the component.
	//
	// Keys use the format
	// 'projects/{project}/locations/{location}/spaces/{space}/applicationTemplates/{application_template}/components/{component}'
	// and values use the format
	// 'projects/{project}/serviceAccounts/{email_address}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#service_account_map DesignCenterApplication#service_account_map}
	ServiceAccountMap *map[string]*string `field:"optional" json:"serviceAccountMap" yaml:"serviceAccountMap"`
}

