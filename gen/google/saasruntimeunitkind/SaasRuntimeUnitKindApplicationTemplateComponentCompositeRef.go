package saasruntimeunitkind


type SaasRuntimeUnitKindApplicationTemplateComponentCompositeRef struct {
	// Reference to the ApplicationTemplate resource, in the format 'projects/{project}/locations/{location}/spaces/{space}/applicationTemplates/{applicationTemplate}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#application_template SaasRuntimeUnitKind#application_template}
	ApplicationTemplate *string `field:"required" json:"applicationTemplate" yaml:"applicationTemplate"`
	// Revision of the ApplicationTemplate, as a full resource name prefixed by 'application_template'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#revision SaasRuntimeUnitKind#revision}
	Revision *string `field:"optional" json:"revision" yaml:"revision"`
}

