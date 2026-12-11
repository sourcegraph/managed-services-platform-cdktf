package saasruntimeunitkind


type SaasRuntimeUnitKindApplicationTemplateComponent struct {
	// Name of the component in the composite ApplicationTemplate (the root module ID, e.g. a composite component ID or 'native-components').
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#component SaasRuntimeUnitKind#component}
	Component *string `field:"optional" json:"component" yaml:"component"`
	// composite_ref block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#composite_ref SaasRuntimeUnitKind#composite_ref}
	CompositeRef *SaasRuntimeUnitKindApplicationTemplateComponentCompositeRef `field:"optional" json:"compositeRef" yaml:"compositeRef"`
	// Revision of the component. If the component does not have a revision, this is the revision of the composite ApplicationTemplate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#revision SaasRuntimeUnitKind#revision}
	Revision *string `field:"optional" json:"revision" yaml:"revision"`
}

