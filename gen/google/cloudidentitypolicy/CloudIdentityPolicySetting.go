package cloudidentitypolicy


type CloudIdentityPolicySetting struct {
	// The type of the Setting.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_policy#type CloudIdentityPolicy#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The value of the Setting as JSON string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_policy#value_json CloudIdentityPolicy#value_json}
	ValueJson *string `field:"required" json:"valueJson" yaml:"valueJson"`
}

