package saasruntimeunitkind


type SaasRuntimeUnitKindOutputVariableMappings struct {
	// name of the variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#variable SaasRuntimeUnitKind#variable}
	Variable *string `field:"required" json:"variable" yaml:"variable"`
	// from block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#from SaasRuntimeUnitKind#from}
	From *SaasRuntimeUnitKindOutputVariableMappingsFrom `field:"optional" json:"from" yaml:"from"`
	// to block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#to SaasRuntimeUnitKind#to}
	To *SaasRuntimeUnitKindOutputVariableMappingsTo `field:"optional" json:"to" yaml:"to"`
}

