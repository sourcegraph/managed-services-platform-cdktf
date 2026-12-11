package agentidentityauthprovider


type AgentIdentityAuthProviderAuthProviderTypeParamsConnectorReferenceAuthProvider struct {
	// Required.
	//
	// The name of the referenced connector. For Gemini Enterprise, this
	// is either a Data Connector name
	// ('projects/{{project}}/locations/{{location}}/collections/{{collection}}/dataConnector'),
	// an Authorization name
	// ('projects/{{project}}/locations/{{location}}/authorizations/{{authorization}}'),
	// or a connector ID (e.g. 'salesforce-connector-prod').
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#connector AgentIdentityAuthProvider#connector}
	Connector *string `field:"required" json:"connector" yaml:"connector"`
	// Optional. Rich Authorization Requests (RFC 9396) detailing targeted OAuth resources/scopes, formatted as a JSON array of JSON objects.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#authorization_details AgentIdentityAuthProvider#authorization_details}
	AuthorizationDetails *string `field:"optional" json:"authorizationDetails" yaml:"authorizationDetails"`
}

