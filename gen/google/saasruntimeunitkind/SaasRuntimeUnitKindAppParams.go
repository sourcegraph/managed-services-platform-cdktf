package saasruntimeunitkind


type SaasRuntimeUnitKindAppParams struct {
	// Grouping used to construct the name of the App Hub Application.
	//
	// Multiple UnitKinds can specify the same group to use the same
	// Application across their respective Units. Corresponds to the
	// app_boundary_id in the ADC composite ApplicationTemplate. If empty,
	// the service creates no App Hub application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#group SaasRuntimeUnitKind#group}
	Group *string `field:"optional" json:"group" yaml:"group"`
	// scope block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#scope SaasRuntimeUnitKind#scope}
	Scope *SaasRuntimeUnitKindAppParamsScope `field:"optional" json:"scope" yaml:"scope"`
}

