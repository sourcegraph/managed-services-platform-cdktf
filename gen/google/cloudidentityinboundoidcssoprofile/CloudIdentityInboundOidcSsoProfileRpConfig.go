package cloudidentityinboundoidcssoprofile


type CloudIdentityInboundOidcSsoProfileRpConfig struct {
	// OAuth2 client ID for OIDC. Must be set together with 'client_secret'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_oidc_sso_profile#client_id CloudIdentityInboundOidcSsoProfile#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// Input only. OAuth2 client secret for OIDC. Must be set together with 'client_id'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_oidc_sso_profile#client_secret CloudIdentityInboundOidcSsoProfile#client_secret}
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
}

