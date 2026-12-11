package cesagent


type CesAgentRemoteA2AAgentA2AConfigApiAuthenticationServiceAccountAuthConfig struct {
	// The email address of the service account used for authenticatation.
	//
	// CES
	// uses this service account to exchange an access token and the access token
	// is then sent in the 'Authorization' header of the request.
	//
	// The service account must have the
	// 'roles/iam.serviceAccountTokenCreator' role granted to the
	// CES service agent
	// 'service-@gcp-sa-ces.iam.gserviceaccount.com'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_agent#service_account CesAgent#service_account}
	ServiceAccount *string `field:"required" json:"serviceAccount" yaml:"serviceAccount"`
	// The OAuth scopes to grant. If not specified, the default scope 'https://www.googleapis.com/auth/cloud-platform' is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_agent#scopes CesAgent#scopes}
	Scopes *[]*string `field:"optional" json:"scopes" yaml:"scopes"`
}

