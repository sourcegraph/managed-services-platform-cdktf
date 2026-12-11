package cloudidentityinboundoidcssoprofile


type CloudIdentityInboundOidcSsoProfileIdpConfig struct {
	// The Issuer identifier for the IdP.
	//
	// Must be a URL. The discovery URL will be derived
	// from this as described in Section 4 of the OIDC specification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_oidc_sso_profile#issuer_uri CloudIdentityInboundOidcSsoProfile#issuer_uri}
	IssuerUri *string `field:"required" json:"issuerUri" yaml:"issuerUri"`
	// The **Change Password URL** of the identity provider.
	//
	// Users will be sent to this URL
	// when changing their passwords at 'myaccount.google.com'. This takes precedence over
	// the change password URL configured at customer-level. Must use 'HTTPS'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_oidc_sso_profile#change_password_uri CloudIdentityInboundOidcSsoProfile#change_password_uri}
	ChangePasswordUri *string `field:"optional" json:"changePasswordUri" yaml:"changePasswordUri"`
}

