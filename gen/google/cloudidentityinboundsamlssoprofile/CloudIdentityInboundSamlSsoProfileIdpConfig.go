package cloudidentityinboundsamlssoprofile


type CloudIdentityInboundSamlSsoProfileIdpConfig struct {
	// The SAML **Entity ID** of the identity provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_saml_sso_profile#entity_id CloudIdentityInboundSamlSsoProfile#entity_id}
	EntityId *string `field:"required" json:"entityId" yaml:"entityId"`
	// The 'SingleSignOnService' endpoint location (sign-in page URL) of the identity provider.
	//
	// This is the URL where the 'AuthnRequest' will be sent. Must use 'HTTPS'.
	// Assumed to accept the 'HTTP-Redirect' binding.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_saml_sso_profile#single_sign_on_service_uri CloudIdentityInboundSamlSsoProfile#single_sign_on_service_uri}
	SingleSignOnServiceUri *string `field:"required" json:"singleSignOnServiceUri" yaml:"singleSignOnServiceUri"`
	// The **Change Password URL** of the identity provider.
	//
	// Users will be sent to this URL
	// when changing their passwords at 'myaccount.google.com'. This takes precedence over
	// the change password URL configured at customer-level. Must use 'HTTPS'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_saml_sso_profile#change_password_uri CloudIdentityInboundSamlSsoProfile#change_password_uri}
	ChangePasswordUri *string `field:"optional" json:"changePasswordUri" yaml:"changePasswordUri"`
	// The **Logout Redirect URL** (sign-out page URL) of the identity provider.
	//
	// When a user
	// clicks the sign-out link on a Google page, they will be redirected to this URL. This is
	// a pure redirect with no attached SAML 'LogoutRequest' i.e. SAML single logout is not
	// supported. Must use 'HTTPS'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_identity_inbound_saml_sso_profile#logout_redirect_uri CloudIdentityInboundSamlSsoProfile#logout_redirect_uri}
	LogoutRedirectUri *string `field:"optional" json:"logoutRedirectUri" yaml:"logoutRedirectUri"`
}

