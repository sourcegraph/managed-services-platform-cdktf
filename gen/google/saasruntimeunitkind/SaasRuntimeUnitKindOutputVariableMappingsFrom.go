package saasruntimeunitkind


type SaasRuntimeUnitKindOutputVariableMappingsFrom struct {
	// Alias of the dependency that the outputVariable will pass its value to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#dependency SaasRuntimeUnitKind#dependency}
	Dependency *string `field:"required" json:"dependency" yaml:"dependency"`
	// Name of the outputVariable on the dependency.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#output_variable SaasRuntimeUnitKind#output_variable}
	OutputVariable *string `field:"required" json:"outputVariable" yaml:"outputVariable"`
}

