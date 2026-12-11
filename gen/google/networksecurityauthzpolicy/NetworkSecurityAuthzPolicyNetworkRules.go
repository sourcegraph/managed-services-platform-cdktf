package networksecurityauthzpolicy


type NetworkSecurityAuthzPolicyNetworkRules struct {
	// from block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/network_security_authz_policy#from NetworkSecurityAuthzPolicy#from}
	From *NetworkSecurityAuthzPolicyNetworkRulesFrom `field:"optional" json:"from" yaml:"from"`
	// to block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/network_security_authz_policy#to NetworkSecurityAuthzPolicy#to}
	To *NetworkSecurityAuthzPolicyNetworkRulesTo `field:"optional" json:"to" yaml:"to"`
}

