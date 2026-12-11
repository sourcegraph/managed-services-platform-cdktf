package saasruntimeunitkind


type SaasRuntimeUnitKindAppParamsScope struct {
	// Scope type. Possible values: TYPE_REGIONAL TYPE_GLOBAL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind#type SaasRuntimeUnitKind#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

