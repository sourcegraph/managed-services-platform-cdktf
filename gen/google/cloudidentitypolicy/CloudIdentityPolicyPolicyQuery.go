package cloudidentitypolicy


type CloudIdentityPolicyPolicyQuery struct {
	// The OrgUnit the query applies to, in the format 'orgUnits/{org_unit_id}'.
	//
	// '{org_unit_id}' is the obfuscated org unit ID, the same value the Admin SDK
	// Directory API returns as 'orgUnitId' without its 'id:' prefix. Org unit paths
	// and display names are not resolved and are rejected for most settings.
	// For detector settings ('settings/detector.*'), the API ignores this value and
	// always applies the policy to, and returns, the customer's root org unit, so any
	// other value produces a diff; set it to the root org unit's ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_policy#org_unit CloudIdentityPolicy#org_unit}
	OrgUnit *string `field:"required" json:"orgUnit" yaml:"orgUnit"`
	// The group that the query applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_policy#group CloudIdentityPolicy#group}
	Group *string `field:"optional" json:"group" yaml:"group"`
	// The CEL query that defines which entities the Policy applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_policy#query CloudIdentityPolicy#query}
	Query *string `field:"optional" json:"query" yaml:"query"`
}

