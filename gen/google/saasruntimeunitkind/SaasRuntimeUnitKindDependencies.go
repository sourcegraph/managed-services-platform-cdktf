package saasruntimeunitkind


type SaasRuntimeUnitKindDependencies struct {
	// An alias for the dependency. Used for input variable mapping.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#alias SaasRuntimeUnitKind#alias}
	Alias *string `field:"required" json:"alias" yaml:"alias"`
	// The unit kind of the dependency.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#unit_kind SaasRuntimeUnitKind#unit_kind}
	UnitKind *string `field:"required" json:"unitKind" yaml:"unitKind"`
}

