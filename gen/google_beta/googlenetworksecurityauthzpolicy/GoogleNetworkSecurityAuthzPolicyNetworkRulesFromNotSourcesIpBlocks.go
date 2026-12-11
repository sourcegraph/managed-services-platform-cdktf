package googlenetworksecurityauthzpolicy


type GoogleNetworkSecurityAuthzPolicyNetworkRulesFromNotSourcesIpBlocks struct {
	// The length of the address range.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_network_security_authz_policy#length GoogleNetworkSecurityAuthzPolicy#length}
	Length *float64 `field:"required" json:"length" yaml:"length"`
	// The address prefix.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_network_security_authz_policy#prefix GoogleNetworkSecurityAuthzPolicy#prefix}
	Prefix *string `field:"required" json:"prefix" yaml:"prefix"`
}

